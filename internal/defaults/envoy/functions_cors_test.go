package envoy

import "testing"

func TestFunctionsOwnTheirCORSPolicy(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		routes := renderedRoutes(t, envoyTemplateData{
			FunctionsCluster: envoyCluster{Enabled: enabled},
			RestCluster:      envoyCluster{Enabled: true},
		})
		functionRoutes := 0
		for _, route := range routes {
			disabled := route.Filters["envoy.filters.http.cors"].Disabled
			if route.Name == "functions-v1-metrics-blocked" {
				continue
			}
			if route.Name == testFunctionsRouteName {
				functionRoutes++
				if !disabled {
					t.Fatal("Functions must receive preflights and control their own CORS responses")
				}
			} else if disabled {
				t.Fatal("disabling CORS for Functions must not disable it for other routes")
			}
		}
		if (enabled && functionRoutes != 1) || (!enabled && functionRoutes != 0) {
			t.Fatalf("functions enabled=%t: got %d routes", enabled, functionRoutes)
		}
	}
}

func TestStudioCORSPolicyPreservesAuthentication(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		routes := renderedRoutes(t, envoyTemplateData{
			StudioCluster:   envoyCluster{Enabled: enabled},
			AuthCluster:     envoyCluster{Enabled: true},
			RestCluster:     envoyCluster{Enabled: true},
			StorageCluster:  envoyCluster{Enabled: true},
			RealtimeCluster: envoyCluster{Enabled: true},
			MetaCluster:     envoyCluster{Enabled: true},
		})
		studioRoutes := 0
		for _, route := range routes {
			disabled := route.Filters["envoy.filters.http.cors"].Disabled
			if route.Route.Cluster != "studio" {
				if disabled {
					t.Fatalf("API route lost CORS: %+v", route.Match)
				}
				continue
			}
			studioRoutes++
			if !disabled {
				t.Fatalf("Studio must not inherit API CORS: %+v", route.Match)
			}
			if route.Match.Prefix == "/" {
				if route.Filters["envoy.filters.http.basic_auth"].Disabled {
					t.Fatal("Studio must still require dashboard credentials")
				}
			} else if rules := route.Filters["envoy.filters.http.rbac"].RBAC.Rules; rules.Action != "DENY" || rules.Policies["deny_all"] == nil {
				t.Fatal("MCP must remain blocked")
			}
		}
		if (enabled && studioRoutes != 3) || (!enabled && studioRoutes != 0) {
			t.Fatalf("Studio enabled=%t: got %d routes", enabled, studioRoutes)
		}
	}
}

func TestFunctionsMetricsAreBlockedBeforeThePublicRoute(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		routes := renderedRoutes(t, envoyTemplateData{
			FunctionsCluster: envoyCluster{Enabled: enabled},
		})
		blocked, public := -1, -1
		for i, route := range routes {
			switch route.Name {
			case "functions-v1-metrics-blocked":
				blocked = i
				if route.Match.Path != "/functions/v1/_internal/metrics" ||
					route.DirectResponse.Status != 404 || route.Route.Cluster != "" {
					t.Fatalf("expected a local 404 for the metrics path, got %+v", route)
				}
			case testFunctionsRouteName:
				public = i
			}
		}
		if enabled && (blocked < 0 || public < 0 || blocked >= public) {
			t.Fatalf("metrics must be blocked before the public Functions route: blocked=%d public=%d", blocked, public)
		}
		if !enabled && (blocked >= 0 || public >= 0) {
			t.Fatal("Functions routes must not exist when the component is disabled")
		}
	}
}
