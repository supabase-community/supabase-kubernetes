# Changelog

## [0.8.7](https://github.com/supabase-community/supabase-kubernetes/compare/v0.8.6...v0.8.7) (2026-12-21)


### ⚠ BREAKING CHANGES

* **operator:** The operator no longer supports Migration resources. Rename spec.migrations to spec.bootstrap in Project manifests and project.migrations to project.bootstrap in Helm values. Run custom SQL migrations separately.

### Features

* **charts:** support extra objects and default hello function ([#298](https://github.com/supabase-community/supabase-kubernetes/issues/298)) ([92d141c](https://github.com/supabase-community/supabase-kubernetes/commit/92d141c88a00dfd27080477319bddd6ad19edba4))
* **operator:** expose internal Edge Functions metrics ([#319](https://github.com/supabase-community/supabase-kubernetes/issues/319)) ([637844b](https://github.com/supabase-community/supabase-kubernetes/commit/637844bb9b13ae6c24c71b66809a9c3b1fea5c25))
* **operator:** support replicas on SingleDatabase ([#305](https://github.com/supabase-community/supabase-kubernetes/issues/305)) ([23289ac](https://github.com/supabase-community/supabase-kubernetes/commit/23289ac4d2a9b6bb8e8bbf9ab4e2366be7cb95ee))


### Bug Fixes

* **auth:** close idle database connections after one second ([#322](https://github.com/supabase-community/supabase-kubernetes/issues/322)) ([53282d2](https://github.com/supabase-community/supabase-kubernetes/commit/53282d2d96f05b31839cf2d3ab3f3d2254c0e129))
* **auth:** disable phone sign-up by default ([#307](https://github.com/supabase-community/supabase-kubernetes/issues/307)) ([0eea98a](https://github.com/supabase-community/supabase-kubernetes/commit/0eea98a102956a6fad9daf3ce8334bb2a5a24b33))
* **envoy:** preserve Bearer tokens regardless of scheme case ([#318](https://github.com/supabase-community/supabase-kubernetes/issues/318)) ([c133e8f](https://github.com/supabase-community/supabase-kubernetes/commit/c133e8f980fa64a1b454440a70e49555e644cfcb))
* **hack:** postgres webhook permissions ([#313](https://github.com/supabase-community/supabase-kubernetes/issues/313)) ([4a219f2](https://github.com/supabase-community/supabase-kubernetes/commit/4a219f24607a467cdb579ee0747c69bab70f7d14))
* **hack:** restrict default API privileges on standalone Postgres ([#323](https://github.com/supabase-community/supabase-kubernetes/issues/323)) ([58033dd](https://github.com/supabase-community/supabase-kubernetes/commit/58033ddce9be80d1f948919477c253f4cd947d80))
* **operator:** preserve Postgres image pg_net permissions ([#312](https://github.com/supabase-community/supabase-kubernetes/issues/312)) ([984e275](https://github.com/supabase-community/supabase-kubernetes/commit/984e2758d8c1262f5e0a208c42e0089fec0e3568))
* **operator:** restrict default Data API privileges during bootstrap ([#314](https://github.com/supabase-community/supabase-kubernetes/issues/314)) ([d86c37a](https://github.com/supabase-community/supabase-kubernetes/commit/d86c37a9d32adca2b4e7e679ab19d372aa8023ba))
* **vector:** collect component logs when the project uses an ExternalDatabase ([#295](https://github.com/supabase-community/supabase-kubernetes/issues/295)) ([4a32681](https://github.com/supabase-community/supabase-kubernetes/commit/4a326815c4a2189e501e60c073f129ecdcd59b7e))


### Documentation

* add service shortcuts and theme-aware banners to the homepage and README ([#317](https://github.com/supabase-community/supabase-kubernetes/issues/317)) ([f3e61bf](https://github.com/supabase-community/supabase-kubernetes/commit/f3e61bf71f21163dd65839534e858ac14e1a25a1))
* **auth:** use the Google-specific nonce option ([#306](https://github.com/supabase-community/supabase-kubernetes/issues/306)) ([0dfbc2a](https://github.com/supabase-community/supabase-kubernetes/commit/0dfbc2a5319c38de3d3d16f2526a0e8b81757f00))
* **charts:** add Helm installation READMEs and sync versions with Release Please ([#321](https://github.com/supabase-community/supabase-kubernetes/issues/321)) ([dd03288](https://github.com/supabase-community/supabase-kubernetes/commit/dd03288dd6e89f7a08c66a8df3714c317f90995c))
* clarify the SAML assertion rate limit ([#308](https://github.com/supabase-community/supabase-kubernetes/issues/308)) ([1fb9e55](https://github.com/supabase-community/supabase-kubernetes/commit/1fb9e5502ad64923df1bdf5e54b820393f1df5e7))
* enlarge banners on mobile in the README and documentation ([c09e8c8](https://github.com/supabase-community/supabase-kubernetes/commit/c09e8c878f0316583281b8a19038928416367a1a))
* introduce versioned documentation with Zensical and GitHub Pages ([#315](https://github.com/supabase-community/supabase-kubernetes/issues/315)) ([6a6b1c0](https://github.com/supabase-community/supabase-kubernetes/commit/6a6b1c0292dfe7ed4c1883d6cbf6605744c4e77c))
* refresh Supabase styling and remove duplicate navigation buttons ([#316](https://github.com/supabase-community/supabase-kubernetes/issues/316)) ([9e1be16](https://github.com/supabase-community/supabase-kubernetes/commit/9e1be164292bc7d2cb1d1fddf7aa1d3d0d221a8e))
* **release:** Before upgrading the Operator, update any Edge Functions that use the built-in ONNX backend for `@huggingface/transformers` or the `caches` global; Edge Runtime v1.82.0 removes both. `Supabase.ai.Session` is unaffected. Reconcile any custom Functions router with the new worker error codes. ([63333ec](https://github.com/supabase-community/supabase-kubernetes/commit/63333ecf7e42cf6d75a18e700187836020c875fb))
* **release:** Storage re-enables row-level security on its tables if it was previously disabled. Review affected policies and test access as `anon` and `authenticated` before upgrading. ([63333ec](https://github.com/supabase-community/supabase-kubernetes/commit/63333ecf7e42cf6d75a18e700187836020c875fb))
* reorganize Supabase Kubernetes deployment and operations guides ([#320](https://github.com/supabase-community/supabase-kubernetes/issues/320)) ([d980399](https://github.com/supabase-community/supabase-kubernetes/commit/d9803995b1b7dccd4723b721bd78ab5bd2267056))


### Code Refactoring

* **operator:** replace Migration resources with Project bootstrap ([#311](https://github.com/supabase-community/supabase-kubernetes/issues/311)) ([507e719](https://github.com/supabase-community/supabase-kubernetes/commit/507e719cdfa41b08796245060dd579338b048783))


### Tests

* **e2e:** split postinstall and upgrade suites ([#310](https://github.com/supabase-community/supabase-kubernetes/issues/310)) ([f6f870a](https://github.com/supabase-community/supabase-kubernetes/commit/f6f870a88106af553a77e8c0bc72a2e334506ee2))
* **e2e:** validate Helm-deployed Supabase stack in isolated Kind cluster ([#300](https://github.com/supabase-community/supabase-kubernetes/issues/300)) ([7aab8ae](https://github.com/supabase-community/supabase-kubernetes/commit/7aab8ae9e7a37546ec5fe212ff87fe0ca327f74b))


### Continuous Integration

* consolidate pull request workflows and validation checks ([#299](https://github.com/supabase-community/supabase-kubernetes/issues/299)) ([0abfd61](https://github.com/supabase-community/supabase-kubernetes/commit/0abfd611a2fc7a21e6fb89d9c64c1c98d300ae95))
* unify OCI releases with Release Please ([#301](https://github.com/supabase-community/supabase-kubernetes/issues/301)) ([b7860a2](https://github.com/supabase-community/supabase-kubernetes/commit/b7860a23168e6e3f984d8d98a88071bb370855c7))


### Miscellaneous Chores

* **github:** add issue and pull request templates ([#303](https://github.com/supabase-community/supabase-kubernetes/issues/303)) ([14cbe96](https://github.com/supabase-community/supabase-kubernetes/commit/14cbe96a17b281a8668cdd255caa3a5f9ff9acb8))
* **operator:** sync Supabase self-hosted 0.8.7 ([63333ec](https://github.com/supabase-community/supabase-kubernetes/commit/63333ecf7e42cf6d75a18e700187836020c875fb))
* release 0.8.7 ([960eb3e](https://github.com/supabase-community/supabase-kubernetes/commit/960eb3e56ce040d62afd294098537f9772330d2f))
* **release:** include all conventional commit types in changelog ([#309](https://github.com/supabase-community/supabase-kubernetes/issues/309)) ([0e8a9bb](https://github.com/supabase-community/supabase-kubernetes/commit/0e8a9bbab2edd1334a4d978b851904017338710a))
