package envoy

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/supabase-community/supabase-kubernetes/internal/assets"
	"sigs.k8s.io/yaml"
)

const (
	testAuthCluster        = "auth"
	testFunctionsRouteName = "functions-v1-all"
)

type testRoute struct {
	Name  string `json:"name"`
	Match struct {
		Path      string `json:"path"`
		Prefix    string `json:"prefix"`
		SafeRegex struct {
			Regex string `json:"regex"`
		} `json:"safe_regex"`
	} `json:"match"`
	Route struct {
		Cluster       string `json:"cluster"`
		PrefixRewrite string `json:"prefix_rewrite"`
		Timeout       string `json:"timeout"`
		IdleTimeout   string `json:"idle_timeout"`
		RegexRewrite  struct {
			Pattern struct {
				Regex string `json:"regex"`
			} `json:"pattern"`
			Substitution string `json:"substitution"`
		} `json:"regex_rewrite"`
	} `json:"route"`
	DirectResponse struct {
		Status int `json:"status"`
	} `json:"direct_response"`
	Filters map[string]struct {
		Disabled bool `json:"disabled"`
		RBAC     struct {
			Rules struct {
				Action   string         `json:"action"`
				Policies map[string]any `json:"policies"`
			} `json:"rules"`
		} `json:"rbac"`
	} `json:"typed_per_filter_config"`
}

type testConnectionManager struct {
	HTTPFilters []struct {
		Name   string `json:"name"`
		Config struct {
			InlineCode string `json:"inline_code"`
		} `json:"typed_config"`
	} `json:"http_filters"`
	StreamIdleTimeout string `json:"stream_idle_timeout"`
	RouteConfig       struct {
		VirtualHosts []struct {
			Routes []testRoute `json:"routes"`
		} `json:"virtual_hosts"`
	} `json:"route_config"`
}

func renderedRoutes(t *testing.T, data envoyTemplateData) []testRoute {
	t.Helper()
	return renderedConnectionManager(t, data).RouteConfig.VirtualHosts[0].Routes
}

func renderedConnectionManager(t *testing.T, data envoyTemplateData) testConnectionManager {
	t.Helper()
	config, err := renderEnvoyTemplate("lds", assets.EnvoyLDSTemplate, data)
	if err != nil {
		t.Fatal(err)
	}
	var listener struct {
		Resources []struct {
			FilterChains []struct {
				Filters []struct {
					Config testConnectionManager `json:"typed_config"`
				} `json:"filters"`
			} `json:"filter_chains"`
		} `json:"resources"`
	}
	if err := yaml.Unmarshal([]byte(config), &listener); err != nil {
		t.Fatal(err)
	}
	for _, resource := range listener.Resources {
		for _, chain := range resource.FilterChains {
			for _, filter := range chain.Filters {
				if hosts := filter.Config.RouteConfig.VirtualHosts; len(hosts) == 1 {
					return filter.Config
				}
			}
		}
	}
	t.Fatal("expected an HTTP connection manager with one virtual host")
	return testConnectionManager{}
}

func TestFunctionsTimeouts(t *testing.T) {
	for _, enabled := range []bool{true, false} {
		routes := renderedRoutes(t, envoyTemplateData{FunctionsCluster: envoyCluster{Enabled: enabled}})
		found := 0
		for _, route := range routes {
			if route.Name != testFunctionsRouteName {
				continue
			}
			found++
			// The runtime must report its own structured error before Envoy times out.
			for name, limit := range map[string]struct {
				value   string
				runtime time.Duration
			}{
				"wall clock": {route.Route.Timeout, 400 * time.Second},
				"idle":       {route.Route.IdleTimeout, 150 * time.Second},
			} {
				duration, err := time.ParseDuration(limit.value)
				if err != nil || duration <= limit.runtime {
					t.Errorf("%s timeout %q must outlast runtime limit %s", name, limit.value, limit.runtime)
				}
			}
		}
		if (enabled && found != 1) || (!enabled && found != 0) {
			t.Fatalf("functions enabled=%t: got %d routes", enabled, found)
		}
	}
}

func matchRoute(routes []testRoute, path string) (testRoute, bool) {
	path, _, _ = strings.Cut(path, "?")
	for _, route := range routes {
		if pattern := route.Match.SafeRegex.Regex; pattern != "" && regexp.MustCompile("^(?:"+pattern+")$").MatchString(path) {
			return route, true
		}
		if route.Match.Path == path || (route.Match.Prefix != "" && strings.HasPrefix(path, route.Match.Prefix)) {
			return route, true
		}
	}
	return testRoute{}, false
}

func TestAuthDiscoveryRoutes(t *testing.T) {
	routes := renderedRoutes(t, envoyTemplateData{
		AuthCluster:   envoyCluster{Enabled: true},
		StudioCluster: envoyCluster{Enabled: true},
	})
	for path, upstream := range map[string]string{
		"/.well-known/oauth-authorization-server/auth/v1": "/.well-known/oauth-authorization-server",
		"/auth/v1/.well-known/oauth-authorization-server": "/.well-known/oauth-authorization-server",
		"/auth/v1/.well-known/openid-configuration":       "/.well-known/openid-configuration",
		"/auth/v1/.well-known/jwks.json":                  "/.well-known/jwks.json",
	} {
		t.Run(path, func(t *testing.T) {
			route, found := matchRoute(routes, path)
			if !found || route.Route.Cluster != testAuthCluster || route.Route.PrefixRewrite != upstream {
				t.Fatalf("discovery request %q does not reach %q on Auth: %+v", path, upstream, route)
			}
			if !route.Filters["envoy.filters.http.basic_auth"].Disabled {
				t.Fatal("discovery must not require Studio credentials")
			}
			rules := route.Filters["envoy.filters.http.rbac"].RBAC.Rules
			if rules.Action != "ALLOW" || rules.Policies["allow_all"] == nil {
				t.Fatal("discovery must be accessible without an API key")
			}
		})
	}
	for _, path := range []string{
		"/.well-known/oauth-authorization-server",
		"/.well-known/oauth-authorization-server/auth/v1/unexpected",
	} {
		route, _ := matchRoute(routes, path)
		if route.Route.Cluster == testAuthCluster {
			t.Errorf("unsupported discovery path %q still reaches Auth", path)
		}
	}
	// The public discovery exceptions must not make the rest of Auth public.
	private, found := matchRoute(routes, "/auth/v1/user")
	if !found || private.Route.Cluster != testAuthCluster || private.Filters["envoy.filters.http.rbac"].RBAC.Rules.Policies["allow_all"] != nil {
		t.Fatal("regular Auth requests must still require an API key")
	}
}

func TestAuthDiscoveryRemovedWithComponent(t *testing.T) {
	routes := renderedRoutes(t, envoyTemplateData{StudioCluster: envoyCluster{Enabled: true}})
	for _, route := range routes {
		if route.Route.Cluster == testAuthCluster {
			t.Fatal("disabled Auth component still has a gateway route")
		}
	}
}

func TestOAuthServerRoutes(t *testing.T) {
	for _, enabled := range []bool{true, false} {
		routes := renderedRoutes(t, envoyTemplateData{
			AuthCluster:   envoyCluster{Enabled: enabled},
			StudioCluster: envoyCluster{Enabled: true},
		})
		for _, endpoint := range []string{"authorize", "clients/register", "token", "userinfo"} {
			path := "/auth/v1/oauth/" + endpoint
			route, found := matchRoute(routes, path+"?client_id=example")
			if !found {
				t.Fatalf("missing route for %s", path)
			}
			if !enabled {
				if route.Route.Cluster == testAuthCluster {
					t.Fatalf("disabled Auth still serves %s", path)
				}
				continue
			}
			if route.Name != "auth-v1-open-oauth" || route.Route.Cluster != testAuthCluster {
				t.Fatalf("OAuth endpoint %s matched %+v", path, route)
			}
			rewrite := route.Route.RegexRewrite
			if got := regexp.MustCompile(rewrite.Pattern.Regex).ReplaceAllString(path, rewrite.Substitution); got != "/oauth/"+endpoint {
				t.Errorf("OAuth upstream path = %q", got)
			}
			for _, filter := range []string{"envoy.filters.http.basic_auth", "envoy.filters.http.lua"} {
				if !route.Filters[filter].Disabled {
					t.Errorf("%s must preserve client credentials without gateway authentication", filter)
				}
			}
			rules := route.Filters["envoy.filters.http.rbac"].RBAC.Rules
			if rules.Action != "ALLOW" || rules.Policies["allow_all"] == nil {
				t.Fatal("OAuth clients must reach Auth without an API key")
			}
		}
		if enabled {
			for _, path := range []string{
				"/auth/v1/oauth/authorizations/test",
				"/auth/v1/admin/oauth/clients",
				"/auth/v1/oauth/token/extra",
				"/auth/v1/oauth/token/",
				"/auth/v1/oauth/userinfo-extra",
				"/auth/v1/oauth/clients/register/extra",
			} {
				route, found := matchRoute(routes, path)
				if !found || route.Name != "auth-v1-protected" || route.Filters["envoy.filters.http.lua"].Disabled {
					t.Errorf("%s must remain protected: %+v", path, route)
				}
			}
		}
	}
}

func TestGatewayTimeouts(t *testing.T) {
	data := envoyTemplateData{
		AuthCluster: envoyCluster{Enabled: true}, RestCluster: envoyCluster{Enabled: true},
		StudioCluster: envoyCluster{Enabled: true}, StorageCluster: envoyCluster{Enabled: true},
		RealtimeCluster: envoyCluster{Enabled: true}, MetaCluster: envoyCluster{Enabled: true},
		FunctionsCluster: envoyCluster{Enabled: true},
	}
	manager := renderedConnectionManager(t, data)
	if manager.StreamIdleTimeout != "300s" {
		t.Fatalf("stream idle timeout = %q", manager.StreamIdleTimeout)
	}
	for _, route := range manager.RouteConfig.VirtualHosts[0].Routes {
		if route.DirectResponse.Status != 0 {
			continue
		}
		if route.Route.Cluster == "functions" {
			if route.Route.Timeout != "410s" || route.Route.IdleTimeout != "160s" {
				t.Fatal("Functions must retain runtime-specific timeout ordering")
			}
		} else if route.Route.Timeout != "0s" || route.Route.IdleTimeout != "" {
			t.Errorf("%s route must allow long active responses and inherit the stream idle timeout: %+v", route.Route.Cluster, route.Route)
		}
	}
}

func TestAuthorizationFallbackRecognizesBearerSchemeCaseInsensitively(t *testing.T) {
	manager := renderedConnectionManager(t, envoyTemplateData{
		AuthCluster: envoyCluster{Enabled: true},
	})
	for _, filter := range manager.HTTPFilters {
		code := filter.Config.InlineCode
		if filter.Name != "envoy.filters.http.lua" || !strings.Contains(code, "local function has_real_jwt(") {
			continue
		}
		if !strings.Contains(code, `string.lower(string.sub(auth_header, 1, 7)) ~= "bearer "`) {
			t.Error("the Authorization fallback must recognize the Bearer scheme regardless of case")
		}
		if !strings.Contains(code, `string.sub(auth_header, 8, 10) ~= "sb_"`) {
			t.Error("the Authorization fallback must still distinguish opaque keys from JWTs")
		}
		return
	}
	t.Fatal("expected an Authorization fallback Lua filter")
}
