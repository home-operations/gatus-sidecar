# Changelog

## Unreleased

### Features

* Generated URLs now include the path segment from `Ingress` rules,
  `HTTPRoute` matches (Exact / PathPrefix; regex matches skipped), and
  Traefik `IngressRoute` `Path()` / `PathPrefix()` matchers
  ([#33](https://github.com/home-operations/gatus-sidecar/issues/33)).
  Trivial paths (`/` and empty) are ignored so single-host probes are
  unchanged.
* Per-resource-type endpoint-name prefixes via `--prefix-ingress`,
  `--prefix-service`, `--prefix-httproute`, and `--prefix-ingressroute`.
  Disambiguates the case where, for example, an Ingress and a Service share
  a `metadata.name` and would otherwise collide in Gatus
  ([#59](https://github.com/home-operations/gatus-sidecar/issues/59)).
* `--gateway-name` and `--ingress-class` may be supplied multiple times.
  Each flag now acts as a set: a resource passes the filter if its gateway
  reference / ingress class matches *any* of the configured values.
* `--log-level=debug|info|warn|error` flag to control verbosity (default
  `info`). Logs are emitted as `log/slog` structured records.

### Code Refactoring

* Full rewrite of the Go module layout. Concrete resource implementations
  collapsed into one `internal/resources` package; controller plumbing
  consolidated under `internal/k8s`; YAML output split into
  `internal/gatus` (Endpoint, template merge, atomic writer, guarded-DNS
  helpers). Binary moves from `cmd/root.go` to `cmd/gatus-sidecar/main.go`.
* Replaced the hand-rolled watch loop with a `dynamicinformer` +
  `workqueue` controller per resource kind: proper resync, missed-event
  recovery, rate-limited retries, and a single batched flush on initial
  sync instead of one write per resource.
* Output file is now written atomically (tempfile + rename) so Gatus never
  reads a partially-written config.
* Logging audited: noisy per-resource warnings (e.g. "no derivable URL")
  demoted to `debug`; transient retries logged at `warn`; terminal failures
  at `error`.

### Tests

* End-to-end test suite under `test/e2e` (build tag `e2e`) drives a real
  Kind cluster, applies fixtures covering all four resource kinds plus
  template inheritance, and asserts on the generated YAML across create /
  update / delete / disable transitions.
* New GitHub Actions workflow (`.github/workflows/e2e.yaml`) runs the Kind
  E2E suite on every PR.

### Documentation

* README rewritten: dropped stale sections, added concise flag reference,
  documented annotation behavior, URL-derivation rules, and the new prefix /
  multi-value-filter / log-level flags.

## [0.6.3](https://github.com/home-operations/gatus-sidecar/compare/0.6.2...0.6.3) (2027-01-02)


### Miscellaneous Chores

* **container:** update image mirror.gcr.io/curlimages/curl (8.23.0 → 8.24.0) ([#309](https://github.com/home-operations/gatus-sidecar/issues/309)) ([9c49307](https://github.com/home-operations/gatus-sidecar/commit/9c49307dfc9db583ef6f1c0a17e8bae757629245))
* **github-action:** update action docker/github-builder (v1.21.0 → v1.22.0) ([#326](https://github.com/home-operations/gatus-sidecar/issues/326)) ([3fbb3e2](https://github.com/home-operations/gatus-sidecar/commit/3fbb3e243240aae40659c958873d786aa7a0794b))
* **github-action:** update action googleapis/release-please-action (v5.0.0 → v5.0.1) ([#313](https://github.com/home-operations/gatus-sidecar/issues/313)) ([ae363f0](https://github.com/home-operations/gatus-sidecar/commit/ae363f0c9cdfddfc82742dfa714a37a614b12e58))
* **github-action:** update action googleapis/release-please-action (v5.0.1 → v5.0.2) ([#316](https://github.com/home-operations/gatus-sidecar/issues/316)) ([b79f372](https://github.com/home-operations/gatus-sidecar/commit/b79f372251153048e10431413dd943e0ebbd7c19))
* **github-action:** update action googleapis/release-please-action (v5.0.2 → v5.0.3) ([#320](https://github.com/home-operations/gatus-sidecar/issues/320)) ([f659a8b](https://github.com/home-operations/gatus-sidecar/commit/f659a8bca7c7330e998605c8f416656afd36ff91))
* **github-action:** update action jdx/mise-action (v5.5.0 → v5.6.0) ([#311](https://github.com/home-operations/gatus-sidecar/issues/311)) ([56f9f21](https://github.com/home-operations/gatus-sidecar/commit/56f9f213b62d83b62fc94bfc45e605acc2e95fe7))
* **github-action:** update action jdx/mise-action (v5.6.0 → v5.6.1) ([#319](https://github.com/home-operations/gatus-sidecar/issues/319)) ([72f56f5](https://github.com/home-operations/gatus-sidecar/commit/72f56f504eff145437113e7838f4c4bcab8506b8))
* **github-action:** update action jdx/mise-action (v5.6.1 → v5.6.2) ([#325](https://github.com/home-operations/gatus-sidecar/issues/325)) ([b1551e2](https://github.com/home-operations/gatus-sidecar/commit/b1551e2939f2182d05dfefdf287b4e185a8ec04c))
* **github-action:** update action jdx/mise-action (v5.6.2 → v5.7.0) ([#332](https://github.com/home-operations/gatus-sidecar/issues/332)) ([f6fc460](https://github.com/home-operations/gatus-sidecar/commit/f6fc46034fb0f43eba04a22be9e97dcb1bfe5253))
* **github-action:** update action jdx/mise-action (v5.7.0 → v5.7.1) ([#333](https://github.com/home-operations/gatus-sidecar/issues/333)) ([729f77d](https://github.com/home-operations/gatus-sidecar/commit/729f77ddd99fb1d8e78593310c5329eeda1e53f0))
* **github-action:** update action jdx/mise-action (v5.7.1 → v5.8.0) ([#335](https://github.com/home-operations/gatus-sidecar/issues/335)) ([d8b5799](https://github.com/home-operations/gatus-sidecar/commit/d8b5799b2e8eafc315e346ecf29d44610cbd9d9d))
* **github-action:** update action zizmorcore/zizmor-action (v0.9.2 → v0.10.0) ([#336](https://github.com/home-operations/gatus-sidecar/issues/336)) ([93b9032](https://github.com/home-operations/gatus-sidecar/commit/93b9032b32328d9a87a28ce25a54de3e7bf43d0a))
* **github-action:** update github-actions ([#304](https://github.com/home-operations/gatus-sidecar/issues/304)) ([5b3b18f](https://github.com/home-operations/gatus-sidecar/commit/5b3b18f21bbe10847744eafb9bb7a5f0e971c9dd))
* **github-action:** update github-actions ([#330](https://github.com/home-operations/gatus-sidecar/issues/330)) ([4d7735d](https://github.com/home-operations/gatus-sidecar/commit/4d7735d4b54e06f17aa77e793e16467ac9f32c34))
* **go:** update kubernetes monorepo (v0.37.3 → v0.37.4) ([#307](https://github.com/home-operations/gatus-sidecar/issues/307)) ([fa88d00](https://github.com/home-operations/gatus-sidecar/commit/fa88d0035e97a05ff5cdf67cb060291973945bde))
* **go:** update kubernetes monorepo (v0.37.4 → v0.38.0) ([#318](https://github.com/home-operations/gatus-sidecar/issues/318)) ([9a0b594](https://github.com/home-operations/gatus-sidecar/commit/9a0b594a74e27c110b7c679ec46a1da4122c1339))
* **go:** update module sigs.k8s.io/gateway-api (v1.7.0 → v1.7.1) ([#323](https://github.com/home-operations/gatus-sidecar/issues/323)) ([1b51338](https://github.com/home-operations/gatus-sidecar/commit/1b513389e288e8cbb35f2ea265f5a4c0e4ac93ad))
* **mise:** update mise tools ([#312](https://github.com/home-operations/gatus-sidecar/issues/312)) ([edbd036](https://github.com/home-operations/gatus-sidecar/commit/edbd036fa04f26c78e9f8269b76c3c75821fbbe9))
* **mise:** update tool aqua:dadav/helm-schema (0.24.0 → 0.25.0) ([#324](https://github.com/home-operations/gatus-sidecar/issues/324)) ([a1f9ffd](https://github.com/home-operations/gatus-sidecar/commit/a1f9ffdfa7ae5216944b81df490c613eed16e62b))
* **mise:** update tool cosign (3.1.6 → 3.1.7) ([#329](https://github.com/home-operations/gatus-sidecar/issues/329)) ([eab9219](https://github.com/home-operations/gatus-sidecar/commit/eab9219296f23080d6bedd2b411f6ce287b8c114))
* **mise:** update tool github:oxc-project/oxc (0.81.0 → 0.82.0) ([#310](https://github.com/home-operations/gatus-sidecar/issues/310)) ([de36a05](https://github.com/home-operations/gatus-sidecar/commit/de36a052cf5f72b42d5c0796f94207af1c963cfc))
* **mise:** update tool github:oxc-project/oxc (0.82.0 → 0.83.0) ([#322](https://github.com/home-operations/gatus-sidecar/issues/322)) ([da86c62](https://github.com/home-operations/gatus-sidecar/commit/da86c62985a7c161da0021cb3a358506b798233a))
* **mise:** update tool github:oxc-project/oxc (0.83.0 → 0.84.0) ([#331](https://github.com/home-operations/gatus-sidecar/issues/331)) ([6c9852d](https://github.com/home-operations/gatus-sidecar/commit/6c9852d362b4c3be7c026f1e38cefe5c861b49a4))
* **mise:** update tool github:oxc-project/oxc (0.84.0 → 0.85.0) ([#334](https://github.com/home-operations/gatus-sidecar/issues/334)) ([d325a09](https://github.com/home-operations/gatus-sidecar/commit/d325a09bb65f2df0e593e9039643d3dd0e7706ed))
* **mise:** update tool go (1.27.4 → 1.27.5) ([#314](https://github.com/home-operations/gatus-sidecar/issues/314)) ([95c498b](https://github.com/home-operations/gatus-sidecar/commit/95c498bcaeb2e7c5c6851af7e719036f20b1b756))
* **mise:** update tool golangci-lint (2.15.0 → 2.16.0) ([#315](https://github.com/home-operations/gatus-sidecar/issues/315)) ([a0010c7](https://github.com/home-operations/gatus-sidecar/commit/a0010c77e2b16c26080a64d876b68d40955ee4af))
* **mise:** update tool helm (4.3.2 → 4.3.3) ([#308](https://github.com/home-operations/gatus-sidecar/issues/308)) ([91571a5](https://github.com/home-operations/gatus-sidecar/commit/91571a5b31d5cc55829d0d2e568f6d7aa8ebcffb))
* **mise:** update tool helm-docs (1.14.2 → 1.15.0) ([#301](https://github.com/home-operations/gatus-sidecar/issues/301)) ([5b86e5d](https://github.com/home-operations/gatus-sidecar/commit/5b86e5d941ca8a3ff4c8c8950ab5743b8e813b31))
* **mise:** update tool helm-docs (1.15.0 → 1.15.1) ([#303](https://github.com/home-operations/gatus-sidecar/issues/303)) ([2f117b4](https://github.com/home-operations/gatus-sidecar/commit/2f117b45f9e89f305cfa767dee79791042e184ec))
* **mise:** update tool helm-docs (1.15.1 → 1.16.0) ([#327](https://github.com/home-operations/gatus-sidecar/issues/327)) ([cd50eee](https://github.com/home-operations/gatus-sidecar/commit/cd50eee53194ab919e88ebbce348b4d8250886f0))
* **mise:** update tool helm-docs (1.16.0 → 1.16.1) ([#328](https://github.com/home-operations/gatus-sidecar/issues/328)) ([7c096da](https://github.com/home-operations/gatus-sidecar/commit/7c096dac99acbfdd2145b42e2ce03a5d1d196b20))
* **mise:** update tool lefthook (2.2.4 → 2.3.0) ([#305](https://github.com/home-operations/gatus-sidecar/issues/305)) ([1c6d324](https://github.com/home-operations/gatus-sidecar/commit/1c6d324a79edf894c9042b3bfda0a671bf006794))
* **mise:** update tool lefthook (2.3.0 → 2.3.1) ([#306](https://github.com/home-operations/gatus-sidecar/issues/306)) ([91b4215](https://github.com/home-operations/gatus-sidecar/commit/91b421599f71bfc1819d191b65adb03e1e2f1f35))
* **mise:** update tool lefthook (2.3.2 → 2.3.3) ([#321](https://github.com/home-operations/gatus-sidecar/issues/321)) ([3279fa1](https://github.com/home-operations/gatus-sidecar/commit/3279fa1baa2fef2509c2ed9286f5fc077b45386d))
* **mise:** update tool yq (4.54.3 → 4.55.1) ([#317](https://github.com/home-operations/gatus-sidecar/issues/317)) ([1d66d7f](https://github.com/home-operations/gatus-sidecar/commit/1d66d7fa243da6ee5a5b6eea3ed8bc4257e7ebe5))
* **mise:** update tool zizmor (1.33.1 → 1.34.0) ([#337](https://github.com/home-operations/gatus-sidecar/issues/337)) ([5a790e0](https://github.com/home-operations/gatus-sidecar/commit/5a790e09300c067bda487c2930f5dd1fae6ab93c))

## [0.6.2](https://github.com/home-operations/gatus-sidecar/compare/0.6.1...0.6.2) (2026-12-03)


### Features

* add OpenShift Route support ([#299](https://github.com/home-operations/gatus-sidecar/issues/299)) ([e2bb678](https://github.com/home-operations/gatus-sidecar/commit/e2bb678116fa2107e1d10f4505c8bdba9cce67f0))


### Continuous Integration

* **release:** compress image layers with zstd ([b3ebf65](https://github.com/home-operations/gatus-sidecar/commit/b3ebf651dcf2cd07dca14c46e7ff93198c0f75f9))
* replace the shared workflow-lint action with zizmor-action ([46da909](https://github.com/home-operations/gatus-sidecar/commit/46da9091abf5bff9300ae56aa09c5dd0a1f2c945))


### Miscellaneous Chores

* **github-action:** update action docker/github-builder (v1.18.1 → v1.19.0) ([#274](https://github.com/home-operations/gatus-sidecar/issues/274)) ([a9b38ca](https://github.com/home-operations/gatus-sidecar/commit/a9b38ca09f2c5f47e218010e9a091562288e508b))
* **github-action:** update action docker/login-action (v4.7.0 → v4.8.0) ([#273](https://github.com/home-operations/gatus-sidecar/issues/273)) ([a3c30a9](https://github.com/home-operations/gatus-sidecar/commit/a3c30a9592fc67bee8524fd4d263c3be5f140cba))
* **github-action:** update action helm/kind-action (v1.15.1 → v1.15.2) ([#272](https://github.com/home-operations/gatus-sidecar/issues/272)) ([20e5661](https://github.com/home-operations/gatus-sidecar/commit/20e566177b932443a43e9d6e68df481eb3b2f0dd))
* **github-action:** update action jdx/mise-action (v5.2.10 → v5.3.0) ([#287](https://github.com/home-operations/gatus-sidecar/issues/287)) ([f268ae2](https://github.com/home-operations/gatus-sidecar/commit/f268ae2e816c91e9887a0fa058a81a5c6fba21a1))
* **github-action:** update action jdx/mise-action (v5.2.4 → v5.2.5) ([#268](https://github.com/home-operations/gatus-sidecar/issues/268)) ([aff4da2](https://github.com/home-operations/gatus-sidecar/commit/aff4da2bd4de48a34944a6f87f3346477ad320d7))
* **github-action:** update action jdx/mise-action (v5.2.6 → v5.2.7) ([#276](https://github.com/home-operations/gatus-sidecar/issues/276)) ([c124cf7](https://github.com/home-operations/gatus-sidecar/commit/c124cf7dbd4e24a223ba55cfd414305c75285436))
* **github-action:** update action jdx/mise-action (v5.2.7 → v5.2.8) ([#279](https://github.com/home-operations/gatus-sidecar/issues/279)) ([273e680](https://github.com/home-operations/gatus-sidecar/commit/273e68091956b6ce1cb6d9a823396278376f1ac4))
* **github-action:** update action jdx/mise-action (v5.2.8 → v5.2.9) ([#284](https://github.com/home-operations/gatus-sidecar/issues/284)) ([d5a9d8e](https://github.com/home-operations/gatus-sidecar/commit/d5a9d8e6a01876976ba4107480a47b5b9f16d766))
* **github-action:** update action jdx/mise-action (v5.3.0 → v5.4.0) ([#297](https://github.com/home-operations/gatus-sidecar/issues/297)) ([da7f61c](https://github.com/home-operations/gatus-sidecar/commit/da7f61c9c2e9195cc98b00b00c11c4e64023b4d6))
* **github-action:** update action zizmorcore/zizmor-action (v0.8.1 → v0.9.2) ([#289](https://github.com/home-operations/gatus-sidecar/issues/289)) ([46a1549](https://github.com/home-operations/gatus-sidecar/commit/46a15491b0594e21bf672a7d6eda12a5ad67f7d7))
* **github-action:** update github-actions ([#270](https://github.com/home-operations/gatus-sidecar/issues/270)) ([78d2462](https://github.com/home-operations/gatus-sidecar/commit/78d2462911db66127afc262a2c3011601d0cc599))
* **github-action:** update github-actions ([#286](https://github.com/home-operations/gatus-sidecar/issues/286)) ([7038b07](https://github.com/home-operations/gatus-sidecar/commit/7038b072bae5a400dc45393b9de4852e7cd393f5))
* **github-release:** update release helm-unittest/helm-unittest (v1.2.1 → v1.3.0) ([#295](https://github.com/home-operations/gatus-sidecar/issues/295)) ([00db0a6](https://github.com/home-operations/gatus-sidecar/commit/00db0a685a04d9dfbd97e2e50646ccd87a4dd25e))
* **go:** update kubernetes monorepo (v0.37.2 → v0.37.3) ([#288](https://github.com/home-operations/gatus-sidecar/issues/288)) ([3d371b8](https://github.com/home-operations/gatus-sidecar/commit/3d371b8869654f96f500c96c4fdbdfb5111cb5a4))
* **mise:** install oxfmt from GitHub releases ([#281](https://github.com/home-operations/gatus-sidecar/issues/281)) ([2a913c6](https://github.com/home-operations/gatus-sidecar/commit/2a913c6c9b2e2ae056a09aabae35611033474d46))
* **mise:** update mise tools ([#296](https://github.com/home-operations/gatus-sidecar/issues/296)) ([e4fb033](https://github.com/home-operations/gatus-sidecar/commit/e4fb03345a55bee29a407d4ec3d25d8eec6f27c1))
* **mise:** update tool cosign (3.1.4 → 3.1.5) ([#294](https://github.com/home-operations/gatus-sidecar/issues/294)) ([dc06bf0](https://github.com/home-operations/gatus-sidecar/commit/dc06bf02a3459f2a4da62db75ac237bc8f2bbb9c))
* **mise:** update tool github:oxc-project/oxc (0.75.0 → 0.78.0) ([#283](https://github.com/home-operations/gatus-sidecar/issues/283)) ([04fe30c](https://github.com/home-operations/gatus-sidecar/commit/04fe30cd48d9a961673cbab905d80cd01faea1cf))
* **mise:** update tool github:oxc-project/oxc (0.78.0 → 0.79.0) ([#285](https://github.com/home-operations/gatus-sidecar/issues/285)) ([3453420](https://github.com/home-operations/gatus-sidecar/commit/345342014c665af59f731cab81ff5639c87ebffc))
* **mise:** update tool github:oxc-project/oxc (0.79.0 → 0.80.0) ([#292](https://github.com/home-operations/gatus-sidecar/issues/292)) ([826a5c4](https://github.com/home-operations/gatus-sidecar/commit/826a5c4be4177a965bb02f0001bd5e7d902a53b0))
* **mise:** update tool github:oxc-project/oxc (0.80.0 → 0.81.0) ([#300](https://github.com/home-operations/gatus-sidecar/issues/300)) ([0a3c762](https://github.com/home-operations/gatus-sidecar/commit/0a3c762a4f5bfbec8a08be7b9a5fa04ea19a1869))
* **mise:** update tool go (1.27.3 → 1.27.4) ([#278](https://github.com/home-operations/gatus-sidecar/issues/278)) ([9821f50](https://github.com/home-operations/gatus-sidecar/commit/9821f501c2a82d33d86a4e4940255aa8831b5d92))
* **mise:** update tool go:golang.org/x/vuln/cmd/govulncheck (1.9.0 → v1.10.0) ([#282](https://github.com/home-operations/gatus-sidecar/issues/282)) ([25d88fd](https://github.com/home-operations/gatus-sidecar/commit/25d88fdbfb66741e5e643eb56c06be1b8fda9533))
* **mise:** update tool helm (4.3.1 → 4.3.2) ([#280](https://github.com/home-operations/gatus-sidecar/issues/280)) ([ad850bf](https://github.com/home-operations/gatus-sidecar/commit/ad850bfecb630587f94f0310e68a6a740e3ada64))
* **mise:** update tool lefthook (2.2.2 → 2.2.3) ([#293](https://github.com/home-operations/gatus-sidecar/issues/293)) ([a9cc632](https://github.com/home-operations/gatus-sidecar/commit/a9cc6321046eae58b223bf107f6e353b96c5124e))
* **mise:** update tool yq (4.54.1 → 4.54.2) ([#275](https://github.com/home-operations/gatus-sidecar/issues/275)) ([5a3cf3b](https://github.com/home-operations/gatus-sidecar/commit/5a3cf3bc38db1edec7d9456d0c7ae6cd89376816))
* **mise:** update tool yq (4.54.2 → 4.54.3) ([#277](https://github.com/home-operations/gatus-sidecar/issues/277)) ([21d895b](https://github.com/home-operations/gatus-sidecar/commit/21d895b573f96923c9d3b0e39197bf19e7ec7af2))
* **mise:** update tool zizmor (1.31.1 → 1.32.0) ([#271](https://github.com/home-operations/gatus-sidecar/issues/271)) ([df93a3c](https://github.com/home-operations/gatus-sidecar/commit/df93a3c10a848c906ef2dcdd41efb7380f766ed4))
* **mise:** update tool zizmor (1.32.0 → 1.33.0) ([#290](https://github.com/home-operations/gatus-sidecar/issues/290)) ([0369d5a](https://github.com/home-operations/gatus-sidecar/commit/0369d5a0f7656f7bf6901df9fc2096a15d4c6eae))
* **mise:** update tool zizmor (1.33.0 → 1.33.1) ([#291](https://github.com/home-operations/gatus-sidecar/issues/291)) ([4e23e63](https://github.com/home-operations/gatus-sidecar/commit/4e23e634432219a92cc4a09691654e1e09018035))

## [0.6.1](https://github.com/home-operations/gatus-sidecar/compare/0.6.0...0.6.1) (2026-11-01)


### Features

* **container:** update image ghcr.io/twin/gatus (v5.37.0 → v5.38.0) ([#263](https://github.com/home-operations/gatus-sidecar/issues/263)) ([c441959](https://github.com/home-operations/gatus-sidecar/commit/c441959520988781bd9be72397331da7707ed666))


### Bug Fixes

* **container:** update image mirror.gcr.io/curlimages/curl (11e64e2 → 3fb7e13) ([#261](https://github.com/home-operations/gatus-sidecar/issues/261)) ([4694fef](https://github.com/home-operations/gatus-sidecar/commit/4694fef889df36d42596ac84868455f3af8a5608))


### Continuous Integration

* **govulncheck:** run the scan on a schedule ([d749dbc](https://github.com/home-operations/gatus-sidecar/commit/d749dbc0c2f16c8d164b99b392a8b834b774ce9d))


### Miscellaneous Chores

* **github-action:** update action jdx/mise-action (v5.2.3 → v5.2.4) ([#265](https://github.com/home-operations/gatus-sidecar/issues/265)) ([b6c77b4](https://github.com/home-operations/gatus-sidecar/commit/b6c77b4977cb467568a04db22083e47f9434d523))
* **go:** update kubernetes monorepo (v0.37.1 → v0.37.2) ([#266](https://github.com/home-operations/gatus-sidecar/issues/266)) ([ed407f7](https://github.com/home-operations/gatus-sidecar/commit/ed407f7982145d0cddbc672b4cbcae56544b2751))
* **go:** update module sigs.k8s.io/gateway-api (v1.6.3 → v1.7.0) ([#267](https://github.com/home-operations/gatus-sidecar/issues/267)) ([21064b8](https://github.com/home-operations/gatus-sidecar/commit/21064b87dc9c7ff0116ba06d3ed986b75363bf9c))
* **mise:** update tool oxfmt (0.74.0 → 0.75.0) ([#264](https://github.com/home-operations/gatus-sidecar/issues/264)) ([4908f0c](https://github.com/home-operations/gatus-sidecar/commit/4908f0c0445d185766945523c5c09f4a1eecc994))
* **renovate:** extend the org preset from home-operations/.github ([26ac1db](https://github.com/home-operations/gatus-sidecar/commit/26ac1db4611be629542d0593708974c493150fcc))

## [0.6.0](https://github.com/home-operations/gatus-sidecar/compare/0.5.5...0.6.0) (2026-10-27)


### ⚠ BREAKING CHANGES

* honor false and null guarded overrides ([#260](https://github.com/home-operations/gatus-sidecar/issues/260))

### Bug Fixes

* honor false and null guarded overrides ([#260](https://github.com/home-operations/gatus-sidecar/issues/260)) ([877bdc0](https://github.com/home-operations/gatus-sidecar/commit/877bdc0bc81ecbc721b55f6daa991baec36f5003))


### Continuous Integration

* mark issues and PRs stale after 180 days, close 14 days later ([17be4e3](https://github.com/home-operations/gatus-sidecar/commit/17be4e35d6dde00b6ba8c7da5b314f79a1e31fbd))


### Miscellaneous Chores

* **github-action:** update action docker/github-builder (v1.18.0 → v1.18.1) ([#257](https://github.com/home-operations/gatus-sidecar/issues/257)) ([a0124a6](https://github.com/home-operations/gatus-sidecar/commit/a0124a6438a7a394cd84315640549e657a43a351))
* **github-action:** update action docker/login-action (v4.6.0 → v4.7.0) ([#258](https://github.com/home-operations/gatus-sidecar/issues/258)) ([2d0868b](https://github.com/home-operations/gatus-sidecar/commit/2d0868bb458f13e43b574db91e8fc2dfbb6c388d))
* **github-action:** update action jdx/mise-action (v5.2.1 → v5.2.2) ([#256](https://github.com/home-operations/gatus-sidecar/issues/256)) ([6969ba5](https://github.com/home-operations/gatus-sidecar/commit/6969ba5feee287bfd540ab36b6b41ae4f5dd5f05))
* **github-action:** update action jdx/mise-action (v5.2.2 → v5.2.3) ([#259](https://github.com/home-operations/gatus-sidecar/issues/259)) ([acd129b](https://github.com/home-operations/gatus-sidecar/commit/acd129bee1a71221481368f0f420c757a5242e5c))
* **github-action:** update github-actions ([#253](https://github.com/home-operations/gatus-sidecar/issues/253)) ([9610b7a](https://github.com/home-operations/gatus-sidecar/commit/9610b7a488ee2cd45870eabe1b47a35980855568))
* **mise:** update tool aqua:dadav/helm-schema (0.23.5 → 0.24.0) ([#251](https://github.com/home-operations/gatus-sidecar/issues/251)) ([e21608d](https://github.com/home-operations/gatus-sidecar/commit/e21608d66ec55e64d0827d49fd8685d02a9a399c))
* **mise:** update tool cosign (3.1.3 → 3.1.4) ([#255](https://github.com/home-operations/gatus-sidecar/issues/255)) ([82a4890](https://github.com/home-operations/gatus-sidecar/commit/82a48909a30d13e7fe5838ccd841b7d1abd43ca9))
* **mise:** update tool oxfmt (0.73.0 → 0.74.0) ([#254](https://github.com/home-operations/gatus-sidecar/issues/254)) ([bbbef28](https://github.com/home-operations/gatus-sidecar/commit/bbbef28ca3ebd2f44c32bfb5ce74f6aadd323eec))

## [0.5.5](https://github.com/home-operations/gatus-sidecar/compare/0.5.4...0.5.5) (2026-10-21)


### Bug Fixes

* **container:** update image mirror.gcr.io/curlimages/curl (a134550 → 11e64e2) ([#247](https://github.com/home-operations/gatus-sidecar/issues/247)) ([00e0aa1](https://github.com/home-operations/gatus-sidecar/commit/00e0aa1d34288cf7566947a70bb7ed132a25c13a))


### Miscellaneous Chores

* **github-action:** update action jdx/mise-action (v5.1.2 → v5.2.0) ([#248](https://github.com/home-operations/gatus-sidecar/issues/248)) ([861ba7d](https://github.com/home-operations/gatus-sidecar/commit/861ba7dbe8b6e96cd98bce6ce975e5c501d9be2f))
* **mise:** update mise tools ([#245](https://github.com/home-operations/gatus-sidecar/issues/245)) ([65318fa](https://github.com/home-operations/gatus-sidecar/commit/65318fa967cfff3807134b5a2fd8f7ae8657a006))
* **mise:** update tool go (1.27.2 → 1.27.3) ([#250](https://github.com/home-operations/gatus-sidecar/issues/250)) ([49a0c2c](https://github.com/home-operations/gatus-sidecar/commit/49a0c2c17cd4e41cf770ffef666fdd3311ff081f))
* **mise:** update tool golangci-lint (2.14.0 → 2.15.0) ([#249](https://github.com/home-operations/gatus-sidecar/issues/249)) ([eb99d9a](https://github.com/home-operations/gatus-sidecar/commit/eb99d9a96194caf6d24c016df656073ae1681ed4))

## [0.5.4](https://github.com/home-operations/gatus-sidecar/compare/0.5.3...0.5.4) (2026-10-18)


### Features

* **container:** update image mirror.gcr.io/curlimages/curl (8.22.0 → 8.23.0) ([#242](https://github.com/home-operations/gatus-sidecar/issues/242)) ([5cbcd90](https://github.com/home-operations/gatus-sidecar/commit/5cbcd90d9de11e007e266f012a50fcb219624ed7))


### Bug Fixes

* avoid redundant Gatus reloads and retry failed parent lookups ([#217](https://github.com/home-operations/gatus-sidecar/issues/217)) ([15f4070](https://github.com/home-operations/gatus-sidecar/commit/15f407044988736cf260ab16614126cb89ba1063))
* **go:** update module sigs.k8s.io/gateway-api (v1.6.2 → v1.6.3) ([#237](https://github.com/home-operations/gatus-sidecar/issues/237)) ([87c9c8f](https://github.com/home-operations/gatus-sidecar/commit/87c9c8f6ef427b76e871bfb1b65a7a59135ac2bc))


### Documentation

* **agents:** point to the org AI Usage Policy instead of restating it ([e1e54bd](https://github.com/home-operations/gatus-sidecar/commit/e1e54bda06386d9c4749593db92057cda58acf83))
* **agents:** update AI usage policy summary ([72a4c00](https://github.com/home-operations/gatus-sidecar/commit/72a4c00e079f67ead96a9bb086587d429a83e04e))


### Continuous Integration

* **renovate:** regenerate generated files on Renovate pull requests ([#240](https://github.com/home-operations/gatus-sidecar/issues/240)) ([d652b08](https://github.com/home-operations/gatus-sidecar/commit/d652b08664298b6bfc89793da60c262ef042a754))
* **renovate:** remove the dispatch workflow ([ab628a9](https://github.com/home-operations/gatus-sidecar/commit/ab628a9a8ef737e833ab3f0981d4c88b86c82996))


### Miscellaneous Chores

* **deps:** bump Go to 1.27.2 and golang.org/x/net to v0.60.0 ([#236](https://github.com/home-operations/gatus-sidecar/issues/236)) ([d2f5406](https://github.com/home-operations/gatus-sidecar/commit/d2f54060b86efe436dd8d3d5044ca5a07f723e7c))
* **github-action:** update action helm/kind-action (v1.15.0 → v1.15.1) ([#235](https://github.com/home-operations/gatus-sidecar/issues/235)) ([c82f3f7](https://github.com/home-operations/gatus-sidecar/commit/c82f3f7cb24fd97671bf3a7cf1965b855e190c92))
* **github-action:** update action jdx/mise-action (v4.3.0 → v5.0.0) ([#223](https://github.com/home-operations/gatus-sidecar/issues/223)) ([d664128](https://github.com/home-operations/gatus-sidecar/commit/d664128ac5fad6865a6418a83b31bbc09feb7825))
* **github-action:** update action jdx/mise-action (v5.0.0 → v5.0.1) ([#227](https://github.com/home-operations/gatus-sidecar/issues/227)) ([f708eba](https://github.com/home-operations/gatus-sidecar/commit/f708eba6437cf63c34647fc96858087007b78048))
* **github-action:** update action jdx/mise-action (v5.0.1 → v5.1.1) ([#230](https://github.com/home-operations/gatus-sidecar/issues/230)) ([596ca82](https://github.com/home-operations/gatus-sidecar/commit/596ca823350cbf9281c4a813d4ecb6e587883a77))
* **github-action:** update github-actions ([#241](https://github.com/home-operations/gatus-sidecar/issues/241)) ([cab5c00](https://github.com/home-operations/gatus-sidecar/commit/cab5c000fcda473fe2e9acafb44423b4e9d73aa0))
* **github-release:** update release helm-unittest/helm-unittest (v1.1.2 → v1.2.0) ([#222](https://github.com/home-operations/gatus-sidecar/issues/222)) ([e91b1d3](https://github.com/home-operations/gatus-sidecar/commit/e91b1d38ddd5af0ca5bb1ae150b4e41c4bbbc7fa))
* **github-release:** update release helm-unittest/helm-unittest (v1.2.0 → v1.2.1) ([#226](https://github.com/home-operations/gatus-sidecar/issues/226)) ([c647515](https://github.com/home-operations/gatus-sidecar/commit/c6475152d90f2412b65b9acb6b1db1898922087a))
* **mise:** update mise tools ([#239](https://github.com/home-operations/gatus-sidecar/issues/239)) ([97cb720](https://github.com/home-operations/gatus-sidecar/commit/97cb720af1bf4ec36f386b7d10552399656895d8))
* **mise:** update tool golangci-lint (2.13.2 → 2.14.0) ([#220](https://github.com/home-operations/gatus-sidecar/issues/220)) ([e48c4f2](https://github.com/home-operations/gatus-sidecar/commit/e48c4f2c194438c005954f2c77b635c74985fc60))
* **mise:** update tool lefthook (2.1.14 → 2.1.15) ([#225](https://github.com/home-operations/gatus-sidecar/issues/225)) ([fd6f6c7](https://github.com/home-operations/gatus-sidecar/commit/fd6f6c78386419dd38937de3f46bdb3fa7156518))
* **mise:** update tool lefthook (2.1.15 → 2.1.16) ([#228](https://github.com/home-operations/gatus-sidecar/issues/228)) ([7cc09bd](https://github.com/home-operations/gatus-sidecar/commit/7cc09bd0e1699b1f3454e9055523bb19475804d9))
* **mise:** update tool lefthook (2.1.16 → 2.1.17) ([#229](https://github.com/home-operations/gatus-sidecar/issues/229)) ([bea60c0](https://github.com/home-operations/gatus-sidecar/commit/bea60c0bcf4df07cdc63ada60096ca5764146e54))
* **mise:** update tool lefthook (2.1.17 → 2.2.0) ([#238](https://github.com/home-operations/gatus-sidecar/issues/238)) ([091552d](https://github.com/home-operations/gatus-sidecar/commit/091552d18f8ed95ee4d3c9514967e1cab889fd9e))
* **mise:** update tool lefthook (2.2.1 → 2.2.2) ([#243](https://github.com/home-operations/gatus-sidecar/issues/243)) ([7165a38](https://github.com/home-operations/gatus-sidecar/commit/7165a389562e09c7ec588dcbcbb7b08ec59cb1e4))
* **mise:** update tool oxfmt (0.68.0 → 0.69.0) ([#214](https://github.com/home-operations/gatus-sidecar/issues/214)) ([648002d](https://github.com/home-operations/gatus-sidecar/commit/648002d05d6f384b048042b3de9cf8daaea936bd))
* **mise:** update tool oxfmt (0.69.0 → 0.70.0) ([#216](https://github.com/home-operations/gatus-sidecar/issues/216)) ([abfff9d](https://github.com/home-operations/gatus-sidecar/commit/abfff9d80f5d42ee5f9573ef9121371cd3c34dee))
* **mise:** update tool oxfmt (0.70.0 → 0.71.0) ([#221](https://github.com/home-operations/gatus-sidecar/issues/221)) ([ca07d7d](https://github.com/home-operations/gatus-sidecar/commit/ca07d7d1705ba3035aa4f5f33b010d67f19dd01a))
* **mise:** update tool oxfmt (0.71.0 → 0.72.0) ([#231](https://github.com/home-operations/gatus-sidecar/issues/231)) ([1107fff](https://github.com/home-operations/gatus-sidecar/commit/1107fff94afbbb87a95d6da72c365090afc119f8))
* **mise:** update tool oxfmt (0.72.0 → 0.73.0) ([#244](https://github.com/home-operations/gatus-sidecar/issues/244)) ([cd0133e](https://github.com/home-operations/gatus-sidecar/commit/cd0133e09084bf6e16f3d89bb5d921ce6a0501e7))
* **mise:** update tool yq (4.53.6 → 4.54.1) ([#224](https://github.com/home-operations/gatus-sidecar/issues/224)) ([390ddb2](https://github.com/home-operations/gatus-sidecar/commit/390ddb22e89ba45d742ebf9f617a50bfd74f075e))
* **mise:** upgrade lockfile to format revision 3 ([5ebd181](https://github.com/home-operations/gatus-sidecar/commit/5ebd181fbca8cab3a9b6e95f0278eb10ed5390e3))

## [0.5.3](https://github.com/home-operations/gatus-sidecar/compare/0.5.2...0.5.3) (2026-09-24)


### Features

* **container:** update image ghcr.io/twin/gatus (v5.36.0 → v5.37.0) ([#213](https://github.com/home-operations/gatus-sidecar/issues/213)) ([2dad113](https://github.com/home-operations/gatus-sidecar/commit/2dad1130592042dab2d44df92b033a0dc8a3173b))
* **container:** update image mirror.gcr.io/curlimages/curl (8.21.0 → 8.22.0) ([#194](https://github.com/home-operations/gatus-sidecar/issues/194)) ([6ce815d](https://github.com/home-operations/gatus-sidecar/commit/6ce815df648a0fbc8a19957ebab919c9c0768526))


### Bug Fixes

* **go:** update kubernetes monorepo (v0.37.0 → v0.37.1) ([#212](https://github.com/home-operations/gatus-sidecar/issues/212)) ([0d191e9](https://github.com/home-operations/gatus-sidecar/commit/0d191e9655d2212e4054bf6f66b526d7de36be6e))
* **go:** update module sigs.k8s.io/gateway-api (v1.6.1 → v1.6.2) ([#196](https://github.com/home-operations/gatus-sidecar/issues/196)) ([c2fedc3](https://github.com/home-operations/gatus-sidecar/commit/c2fedc3a757dce99718817c22f1fa22ca9d34091))


### Documentation

* **agents:** derive Go version from go.mod ([3abdb0a](https://github.com/home-operations/gatus-sidecar/commit/3abdb0a9e59638c1f5cce2ade99575f3737dce73))


### Continuous Integration

* **github-action:** Update action home-operations/.github/actions/workflow-lint (v1.0.3 → v1.0.4) ([#210](https://github.com/home-operations/gatus-sidecar/issues/210)) ([7ac628e](https://github.com/home-operations/gatus-sidecar/commit/7ac628ecd9cfb0b5e4261cc1e932aecb507d091a))


### Miscellaneous Chores

* **github-action:** update action docker/setup-buildx-action (v4.4.0 → v4.4.1) ([#211](https://github.com/home-operations/gatus-sidecar/issues/211)) ([f95c5fe](https://github.com/home-operations/gatus-sidecar/commit/f95c5fe9fce63cfb45f43d9ff6bae51e8188a3cc))
* **github-action:** update action helm/kind-action (v1.14.0 → v1.15.0) ([#199](https://github.com/home-operations/gatus-sidecar/issues/199)) ([643a0d7](https://github.com/home-operations/gatus-sidecar/commit/643a0d7e24f83a707135ea5c2c6c82e1b6c9ad01))
* **github-action:** update action jdx/mise-action (v4.2.5 → v4.3.0) ([#191](https://github.com/home-operations/gatus-sidecar/issues/191)) ([7cc09ac](https://github.com/home-operations/gatus-sidecar/commit/7cc09ac906e2744b32b57dcfbe5dff18402f1c9c))
* **github-action:** update action kindest/node (v1.34.0 → v1.37.0) ([#204](https://github.com/home-operations/gatus-sidecar/issues/204)) ([05f2899](https://github.com/home-operations/gatus-sidecar/commit/05f289909c1cedec7ebdcb5820be785064a49cc3))
* **github-action:** update action ubuntu (24.04 → 26.04) ([#209](https://github.com/home-operations/gatus-sidecar/issues/209)) ([bdff8df](https://github.com/home-operations/gatus-sidecar/commit/bdff8dfce6e865516ea9c44761af2f38da55852e))
* **github-action:** update github-actions ([#208](https://github.com/home-operations/gatus-sidecar/issues/208)) ([42d6257](https://github.com/home-operations/gatus-sidecar/commit/42d6257febe196f94d5e6dc0bc10927361b48841))
* **github-release:** update release kubernetes-sigs/kind to v0.33.0 ([#205](https://github.com/home-operations/gatus-sidecar/issues/205)) ([f51ed93](https://github.com/home-operations/gatus-sidecar/commit/f51ed933db0254c4aed814fe67b11db49522cf20))
* **mise:** update tool aqua:dadav/helm-schema (0.23.4 → 0.23.5) ([#189](https://github.com/home-operations/gatus-sidecar/issues/189)) ([86547c5](https://github.com/home-operations/gatus-sidecar/commit/86547c52ba90b94d624a35f5f9440e86c5450204))
* **mise:** update tool go (1.27.0 → 1.27.1) ([#198](https://github.com/home-operations/gatus-sidecar/issues/198)) ([898cb8e](https://github.com/home-operations/gatus-sidecar/commit/898cb8e457bdb12a46557348f9ada71df4e74c19))
* **mise:** update tool go:golang.org/x/vuln/cmd/govulncheck (1.7.0 → v1.8.0) ([#200](https://github.com/home-operations/gatus-sidecar/issues/200)) ([58bcc45](https://github.com/home-operations/gatus-sidecar/commit/58bcc456d0140428f7dfb8d5eea977de0a3631dd))
* **mise:** update tool golangci-lint (2.13.1 → 2.13.2) ([#192](https://github.com/home-operations/gatus-sidecar/issues/192)) ([7e0662b](https://github.com/home-operations/gatus-sidecar/commit/7e0662be75be782fa9bcfb43c02d9e4b8574a153))
* **mise:** update tool helm (4.2.4 → 4.3.0) ([#203](https://github.com/home-operations/gatus-sidecar/issues/203)) ([26099d4](https://github.com/home-operations/gatus-sidecar/commit/26099d48284d21a9dd7a8b2c4f3e781dd742f1bb))
* **mise:** update tool lefthook (2.1.11 → 2.1.12) ([#193](https://github.com/home-operations/gatus-sidecar/issues/193)) ([ea83f2b](https://github.com/home-operations/gatus-sidecar/commit/ea83f2b3103ec3369c1ddfd16df7b6f659607950))
* **mise:** update tool lefthook (2.1.12 → 2.1.14) ([#206](https://github.com/home-operations/gatus-sidecar/issues/206)) ([799b9c8](https://github.com/home-operations/gatus-sidecar/commit/799b9c86187d413d970805eab9740341b77f1ed5))
* **mise:** update tool oxfmt (0.64.0 → 0.65.0) ([#190](https://github.com/home-operations/gatus-sidecar/issues/190)) ([6886ffb](https://github.com/home-operations/gatus-sidecar/commit/6886ffb6ef2512d2e71eb863889f8322acd7eeb7))
* **mise:** update tool oxfmt (0.65.0 → 0.66.0) ([#197](https://github.com/home-operations/gatus-sidecar/issues/197)) ([e3fb6fe](https://github.com/home-operations/gatus-sidecar/commit/e3fb6fe6837fe67f4f960f04ed8fa9e17e3e49f5))
* **mise:** update tool oxfmt (0.66.0 → 0.67.0) ([#201](https://github.com/home-operations/gatus-sidecar/issues/201)) ([01ff887](https://github.com/home-operations/gatus-sidecar/commit/01ff887a87385e5c9768b947c7deff131aeb55e7))
* **mise:** update tool oxfmt (0.67.0 → 0.68.0) ([#207](https://github.com/home-operations/gatus-sidecar/issues/207)) ([08e1abf](https://github.com/home-operations/gatus-sidecar/commit/08e1abf311561853555c9ac8eb1cd76de33f2f12))
* **mise:** update tool zizmor (1.29.0 → 1.30.0) ([#195](https://github.com/home-operations/gatus-sidecar/issues/195)) ([e36fae9](https://github.com/home-operations/gatus-sidecar/commit/e36fae9e5e70e655d98fa5537209284e85d24151))
* **mise:** update tool zizmor (1.30.0 → 1.30.1) ([#202](https://github.com/home-operations/gatus-sidecar/issues/202)) ([baf1a67](https://github.com/home-operations/gatus-sidecar/commit/baf1a67430691d287b3e34ae2bea57322d1206b2))

## [0.5.2](https://github.com/home-operations/gatus-sidecar/compare/0.5.1...0.5.2) (2026-08-27)


### Features

* **go:** update kubernetes monorepo (v0.36.4 → v0.37.0) ([#186](https://github.com/home-operations/gatus-sidecar/issues/186)) ([631d442](https://github.com/home-operations/gatus-sidecar/commit/631d4420f58108519a5977e475f0281d6513a91d))


### Bug Fixes

* drop UPX compression, packed binaries segfault (upx/upx[#18902](https://github.com/home-operations/gatus-sidecar/issues/18902)) ([#187](https://github.com/home-operations/gatus-sidecar/issues/187)) ([1648285](https://github.com/home-operations/gatus-sidecar/commit/16482850ac0d3912b53156a861137c3f4d55ea0e))


### Documentation

* **readme:** set GATUS_CONFIG_PATH so Gatus loads the sidecar file ([#185](https://github.com/home-operations/gatus-sidecar/issues/185)) ([2a0efc3](https://github.com/home-operations/gatus-sidecar/commit/2a0efc34b2941b14a3411818e8b4670bee56ca2e))


### Miscellaneous Chores

* **github-action:** update action docker/github-builder (v1.16.0 → v1.17.0) ([#184](https://github.com/home-operations/gatus-sidecar/issues/184)) ([594cb8d](https://github.com/home-operations/gatus-sidecar/commit/594cb8d050b755f86e5676ebd5b5ec936997eac0))
* **github-action:** update action docker/setup-buildx-action (v4.2.0 → v4.3.0) ([#181](https://github.com/home-operations/gatus-sidecar/issues/181)) ([b5c926d](https://github.com/home-operations/gatus-sidecar/commit/b5c926dfa4a3885ce1579f6073488cad5add805f))
* **mise:** update mise tools ([#183](https://github.com/home-operations/gatus-sidecar/issues/183)) ([1a0a3a8](https://github.com/home-operations/gatus-sidecar/commit/1a0a3a8a1c3ea18576fe7e9d2b6922ada3fe9f58))
* **mise:** update tool oxfmt (0.63.0 → 0.64.0) ([#179](https://github.com/home-operations/gatus-sidecar/issues/179)) ([febe4c9](https://github.com/home-operations/gatus-sidecar/commit/febe4c9beec0d7137da038c6d79419119ae5814e))
* **mise:** update tool yq (4.53.3 → 4.53.4) ([#180](https://github.com/home-operations/gatus-sidecar/issues/180)) ([163a5d0](https://github.com/home-operations/gatus-sidecar/commit/163a5d07930233d89db534d1b1924b3f0a051d2e))

## [0.5.1](https://github.com/home-operations/gatus-sidecar/compare/0.5.0...0.5.1) (2026-08-21)


### Bug Fixes

* **go:** update to go 1.27.0 ([#177](https://github.com/home-operations/gatus-sidecar/issues/177)) ([a41a3cf](https://github.com/home-operations/gatus-sidecar/commit/a41a3cfeecae766a7def8d304d17471b815a58b0))

## [0.5.0](https://github.com/home-operations/gatus-sidecar/compare/0.4.1...0.5.0) (2026-08-21)


### ⚠ BREAKING CHANGES

* **resources:** fully qualify Service endpoint hostnames ([#175](https://github.com/home-operations/gatus-sidecar/issues/175))

### Bug Fixes

* **chart:** keep example comments out of unrelated schema descriptions ([#170](https://github.com/home-operations/gatus-sidecar/issues/170)) ([97036e4](https://github.com/home-operations/gatus-sidecar/commit/97036e46f6d6c711dcd4279a7589e2e20aa2f838))
* **go:** update kubernetes monorepo (v0.36.3 → v0.36.4) ([#176](https://github.com/home-operations/gatus-sidecar/issues/176)) ([0cfc3b2](https://github.com/home-operations/gatus-sidecar/commit/0cfc3b22283d8e8a4201e96ab2c6c931495c8adb))
* **resources:** fully qualify Service endpoint hostnames ([#175](https://github.com/home-operations/gatus-sidecar/issues/175)) ([8401d11](https://github.com/home-operations/gatus-sidecar/commit/8401d1189ed68d3aa8f35ded6c67c909970e62b0))


### Documentation

* **readme:** fix invalid per-endpoint alert example and note alerting prerequisite ([#173](https://github.com/home-operations/gatus-sidecar/issues/173)) ([3952778](https://github.com/home-operations/gatus-sidecar/commit/3952778cab2b38e6a71a013289ad6649743ddf4f))

## [0.4.1](https://github.com/home-operations/gatus-sidecar/compare/0.4.0...0.4.1) (2026-08-18)


### Features

* **chart:** expose pod dnsPolicy and dnsConfig ([#169](https://github.com/home-operations/gatus-sidecar/issues/169)) ([f5aefc3](https://github.com/home-operations/gatus-sidecar/commit/f5aefc3403eef9e031e53c020d7944254e144b95))


### Bug Fixes

* **ci:** fail the merge gate on cancelled jobs, and key the lint cache on the toolchain ([#144](https://github.com/home-operations/gatus-sidecar/issues/144)) ([e054cd5](https://github.com/home-operations/gatus-sidecar/commit/e054cd5d08c0a9b96bdf5054f62ac102f46a44cd))
* **go:** update module go (1.26.4 → 1.26.5) ([#155](https://github.com/home-operations/gatus-sidecar/issues/155)) ([78207d4](https://github.com/home-operations/gatus-sidecar/commit/78207d498f7fb6d3d551cabe1cb099ee0f1dc2cb))


### Documentation

* add AGENTS.md with Go conventions ([#148](https://github.com/home-operations/gatus-sidecar/issues/148)) ([3dfda7c](https://github.com/home-operations/gatus-sidecar/commit/3dfda7c3cb54afc271d0b03729fab31c12488492))
* point the CI badge at ci.yaml ([#134](https://github.com/home-operations/gatus-sidecar/issues/134)) ([71531e6](https://github.com/home-operations/gatus-sidecar/commit/71531e616e7dec7340545cdd5343073f5861a73c))


### Build System

* **mise:** add actionlint and refresh the lockfile ([#136](https://github.com/home-operations/gatus-sidecar/issues/136)) ([831c5a4](https://github.com/home-operations/gatus-sidecar/commit/831c5a4b9a36524df8178fdbae1c72ca35c3b635))


### Continuous Integration

* gate pull requests on a single Build Success check ([#133](https://github.com/home-operations/gatus-sidecar/issues/133)) ([73dad7a](https://github.com/home-operations/gatus-sidecar/commit/73dad7a06506e150dd1c77b3487bea55ae29bfb0))
* **github-action:** Update action actions/stale (v10.4.0 → v11.0.0) ([#145](https://github.com/home-operations/gatus-sidecar/issues/145)) ([23d5542](https://github.com/home-operations/gatus-sidecar/commit/23d5542ebff9bf7d2cda122b8ff3e5b1bbbbe9fd))
* **github-action:** Update action docker/github-builder (v1.14.0 → v1.15.0) ([#143](https://github.com/home-operations/gatus-sidecar/issues/143)) ([12acfd2](https://github.com/home-operations/gatus-sidecar/commit/12acfd2005071b3fcbc38a7e1c505c822a44b000))
* **github-action:** Update action docker/github-builder (v1.15.0 → v1.16.0) ([#158](https://github.com/home-operations/gatus-sidecar/issues/158)) ([f9b43af](https://github.com/home-operations/gatus-sidecar/commit/f9b43af1a78687d5662e4f0598e08cb86346a6e3))
* **github-action:** Update action docker/login-action (v4.5.0 → v4.5.1) ([#139](https://github.com/home-operations/gatus-sidecar/issues/139)) ([8e67491](https://github.com/home-operations/gatus-sidecar/commit/8e674915f8aeca84280b280a79445b7a3c54fb78))
* **github-action:** Update action docker/login-action (v4.5.1 → v4.5.2) ([#146](https://github.com/home-operations/gatus-sidecar/issues/146)) ([a703c3e](https://github.com/home-operations/gatus-sidecar/commit/a703c3e8ef7efa19beafddbbd1fdc447940f10c9))
* **github-action:** Update action docker/login-action (v4.5.2 → v4.6.0) ([#149](https://github.com/home-operations/gatus-sidecar/issues/149)) ([29cd165](https://github.com/home-operations/gatus-sidecar/commit/29cd165ef87d4d9e28f9f1398fcb12b1016930b1))
* **github-action:** Update action home-operations/.github/actions/workflow-lint (v1.0.2 → v1.0.3) ([#154](https://github.com/home-operations/gatus-sidecar/issues/154)) ([1c3100f](https://github.com/home-operations/gatus-sidecar/commit/1c3100fc3f13b502fede0e0f030857a7bfbe2050))
* **github-action:** Update action jdx/mise-action (v4.2.1 → v4.2.2) ([#138](https://github.com/home-operations/gatus-sidecar/issues/138)) ([c1cb797](https://github.com/home-operations/gatus-sidecar/commit/c1cb7973ffae15878d5635a17f1d18b1062b8db6))
* **github-action:** Update action jdx/mise-action (v4.2.2 → v4.2.3) ([#141](https://github.com/home-operations/gatus-sidecar/issues/141)) ([07739da](https://github.com/home-operations/gatus-sidecar/commit/07739daa8e005aa66fbecd8c3866bd3baa0e3c3e))
* **github-action:** Update action jdx/mise-action (v4.2.3 → v4.2.4) ([#156](https://github.com/home-operations/gatus-sidecar/issues/156)) ([ad2bbef](https://github.com/home-operations/gatus-sidecar/commit/ad2bbef105cccc125a463885cef4c3a1d350dd8a))
* **github-action:** update workflow-lint action (1.0.0 → v1.0.2) ([#151](https://github.com/home-operations/gatus-sidecar/issues/151)) ([8bf4e80](https://github.com/home-operations/gatus-sidecar/commit/8bf4e80a79e322c94416e2e5ed4a422a7ab96a0f))
* lint workflows with the shared composite action ([#137](https://github.com/home-operations/gatus-sidecar/issues/137)) ([7110013](https://github.com/home-operations/gatus-sidecar/commit/7110013d616ae3ce3bbd4b6167de62d68c1e5d84))
* skip release-please version-bump PRs in checks ([#132](https://github.com/home-operations/gatus-sidecar/issues/132)) ([942818b](https://github.com/home-operations/gatus-sidecar/commit/942818b7ffcb28c7c1bfd49b56541537b819ef5c))
* wire govulncheck into mise and CI ([#153](https://github.com/home-operations/gatus-sidecar/issues/153)) ([3215692](https://github.com/home-operations/gatus-sidecar/commit/3215692f9d09a32fc338b272e18ab4aba053664e))


### Miscellaneous Chores

* **github-action:** update action jdx/mise-action (v4.2.4 → v4.2.5) ([#163](https://github.com/home-operations/gatus-sidecar/issues/163)) ([ea36762](https://github.com/home-operations/gatus-sidecar/commit/ea3676272bde58ffd6ba0e4cb4585ece80a2815c))
* **go:** pin go directive to 1.26.0 ([#164](https://github.com/home-operations/gatus-sidecar/issues/164)) ([ef1e90f](https://github.com/home-operations/gatus-sidecar/commit/ef1e90f8623d5dd2f4e80e5be705e29d731a8d0c))
* **mise:** prune lockfile to used platforms ([#152](https://github.com/home-operations/gatus-sidecar/issues/152)) ([985f054](https://github.com/home-operations/gatus-sidecar/commit/985f054c251c1e5e9bb16fad0df38ff9bd58a6c8))
* **mise:** Update tool cosign (3.1.2 → 3.1.3) ([#159](https://github.com/home-operations/gatus-sidecar/issues/159)) ([bfc4666](https://github.com/home-operations/gatus-sidecar/commit/bfc46666f8fb97953fe0b9e34f65de1dc0b8caf5))
* **mise:** update tool go (1.26.5 → 1.26.6) ([#167](https://github.com/home-operations/gatus-sidecar/issues/167)) ([91d1df7](https://github.com/home-operations/gatus-sidecar/commit/91d1df776e37ad7f5102e9bc2af04829bbd85f40))
* **mise:** update tool go:golang.org/x/vuln/cmd/govulncheck (1.6.0 → v1.7.0) ([#162](https://github.com/home-operations/gatus-sidecar/issues/162)) ([c1c0045](https://github.com/home-operations/gatus-sidecar/commit/c1c0045e5810bdfac0d86c8fba42472e50d2be07))
* **mise:** update tool helm (4.2.3 → 4.2.4) ([#166](https://github.com/home-operations/gatus-sidecar/issues/166)) ([54d9e8f](https://github.com/home-operations/gatus-sidecar/commit/54d9e8fbd4eaf7e224ab221a5301cdd9da9d8e70))
* **mise:** Update tool oxfmt (0.60.0 → 0.61.0) ([#140](https://github.com/home-operations/gatus-sidecar/issues/140)) ([afe9a57](https://github.com/home-operations/gatus-sidecar/commit/afe9a57c88a4ae90563d7b74163ba6bd1f55edb1))
* **mise:** Update tool oxfmt (0.61.0 → 0.62.0) ([#157](https://github.com/home-operations/gatus-sidecar/issues/157)) ([ce27824](https://github.com/home-operations/gatus-sidecar/commit/ce2782482b38efa0e28989021e1b18796e66bba5))
* **mise:** Update tool oxfmt (0.62.0 → 0.63.0) ([#160](https://github.com/home-operations/gatus-sidecar/issues/160)) ([1b1a9b6](https://github.com/home-operations/gatus-sidecar/commit/1b1a9b61b61f729cc876cbe8102a1b5f0b21ed5a))
* **mise:** Update tool zizmor (1.28.0 → 1.29.0) ([#150](https://github.com/home-operations/gatus-sidecar/issues/150)) ([c51caab](https://github.com/home-operations/gatus-sidecar/commit/c51caab6001cec057a68f972898149b335ed8b03))
* **release-please:** standardize the release pull request title pattern ([#147](https://github.com/home-operations/gatus-sidecar/issues/147)) ([588de11](https://github.com/home-operations/gatus-sidecar/commit/588de11f34c52284212fe42ed94ffd567c845650))
* standardize release-please changelog sections ([#142](https://github.com/home-operations/gatus-sidecar/issues/142)) ([c4779cd](https://github.com/home-operations/gatus-sidecar/commit/c4779cd1a933ace3c67a986807a7b65ce902b42f))

## [0.4.0](https://github.com/home-operations/gatus-sidecar/compare/0.3.6...0.4.0) (2026-07-25)


### ⚠ BREAKING CHANGES

* **helm:** stamp the chart version and pin the gatus image digest ([#131](https://github.com/home-operations/gatus-sidecar/issues/131))

### Features

* **deps:** update module sigs.k8s.io/gateway-api (v1.5.1 → v1.6.0) ([#112](https://github.com/home-operations/gatus-sidecar/issues/112)) ([5388bea](https://github.com/home-operations/gatus-sidecar/commit/5388bea7eab29f3de9d24b3a570dd7c1281b7c83))
* **helm:** stamp the chart version and pin the gatus image digest ([#131](https://github.com/home-operations/gatus-sidecar/issues/131)) ([13b0adf](https://github.com/home-operations/gatus-sidecar/commit/13b0adf01f4754936401dfae39284ed49eae149a))


### Bug Fixes

* **deps:** update kubernetes monorepo (v0.36.2 → v0.36.3) ([#128](https://github.com/home-operations/gatus-sidecar/issues/128)) ([a3cfbd2](https://github.com/home-operations/gatus-sidecar/commit/a3cfbd24b3462ce6fa527cec97f7961f6ddde70c))
* **deps:** update module sigs.k8s.io/gateway-api (v1.6.0 → v1.6.1) ([#121](https://github.com/home-operations/gatus-sidecar/issues/121)) ([61067ac](https://github.com/home-operations/gatus-sidecar/commit/61067aced3d4c724cbdd419ce5bc8335c0418bf2))


### Styles

* indent markdown at 2 to match embedded yaml ([#124](https://github.com/home-operations/gatus-sidecar/issues/124)) ([4bfe049](https://github.com/home-operations/gatus-sidecar/commit/4bfe049f6c42680234b0e51e738281bc21dd3211))


### Miscellaneous Chores

* **github-release:** Update release helm-unittest/helm-unittest (v1.1.1 → v1.1.2) ([#130](https://github.com/home-operations/gatus-sidecar/issues/130)) ([f825d4d](https://github.com/home-operations/gatus-sidecar/commit/f825d4dfd66a32ec6ffc75b3c49f19263b344425))
* **mise:** Lock file maintenance tool ([#127](https://github.com/home-operations/gatus-sidecar/issues/127)) ([c980dd7](https://github.com/home-operations/gatus-sidecar/commit/c980dd7ed4eddad476bb0ea946f8ccb302f7660f))
* **mise:** Update tool cosign (3.1.1 → 3.1.2) ([#123](https://github.com/home-operations/gatus-sidecar/issues/123)) ([1e278d4](https://github.com/home-operations/gatus-sidecar/commit/1e278d4e11d88b3e2719585ec0d94cae24c2ce2b))
* **mise:** Update tool go (1.26.4 → 1.26.5) ([#117](https://github.com/home-operations/gatus-sidecar/issues/117)) ([eaac68a](https://github.com/home-operations/gatus-sidecar/commit/eaac68a6ac3ed6b1838db01ec3b7ea33296e19ba))
* **mise:** Update tool helm (4.2.2 → 4.2.3) ([#118](https://github.com/home-operations/gatus-sidecar/issues/118)) ([c8de7bc](https://github.com/home-operations/gatus-sidecar/commit/c8de7bc7d8168e92f5e3e6f3af92861405dbcf08))
* **mise:** Update tool lefthook (2.1.9 → 2.1.10) ([#116](https://github.com/home-operations/gatus-sidecar/issues/116)) ([087e5b2](https://github.com/home-operations/gatus-sidecar/commit/087e5b24fff25039c9bade54c3d1860a416905fd))
* **mise:** Update tool oxfmt (0.56.0 → 0.57.0) ([#113](https://github.com/home-operations/gatus-sidecar/issues/113)) ([138ba33](https://github.com/home-operations/gatus-sidecar/commit/138ba333bd109936015a05ab3e1c21b953103ef8))
* **mise:** Update tool oxfmt (0.57.0 → 0.58.0) ([#115](https://github.com/home-operations/gatus-sidecar/issues/115)) ([159d39b](https://github.com/home-operations/gatus-sidecar/commit/159d39bfe42ec43c00879a9a3d41cf69d331ab54))
* **mise:** Update tool oxfmt (0.58.0 → 0.59.0) ([#119](https://github.com/home-operations/gatus-sidecar/issues/119)) ([f1e403f](https://github.com/home-operations/gatus-sidecar/commit/f1e403f94034fb1885c37a282154af0622fa85fe))
* **mise:** Update tool oxfmt (0.59.0 → 0.60.0) ([#126](https://github.com/home-operations/gatus-sidecar/issues/126)) ([01cbcc3](https://github.com/home-operations/gatus-sidecar/commit/01cbcc376b90fc0cca31c8fefe329f6a656c7697))
* **mise:** Update tool zizmor (1.26.1 → 1.27.0) ([#120](https://github.com/home-operations/gatus-sidecar/issues/120)) ([98cb2bf](https://github.com/home-operations/gatus-sidecar/commit/98cb2bf30804cf798788a921acee5b063c23d064))
* **mise:** Update tool zizmor (1.27.0 → 1.28.0) ([#125](https://github.com/home-operations/gatus-sidecar/issues/125)) ([703e52f](https://github.com/home-operations/gatus-sidecar/commit/703e52fad2864cb221c313a05f3d78603795efb6))

## [0.3.6](https://github.com/home-operations/gatus-sidecar/compare/0.3.5...0.3.6) (2026-06-28)


### Features

* **container:** update image mirror.gcr.io/curlimages/curl (8.20.0 → 8.21.0) ([#109](https://github.com/home-operations/gatus-sidecar/issues/109)) ([761bfb4](https://github.com/home-operations/gatus-sidecar/commit/761bfb43fbe87fa4c116ed1f3333ada879c13a0f))


### Miscellaneous Chores

* add minimumGroupSize to Go toolchain configuration ([e4878a1](https://github.com/home-operations/gatus-sidecar/commit/e4878a1024bfd864805b7a250579ebd4498d0437))
* **mise:** Update tool oxfmt (0.55.0 → 0.56.0) ([#107](https://github.com/home-operations/gatus-sidecar/issues/107)) ([100236c](https://github.com/home-operations/gatus-sidecar/commit/100236cf2caf4c3882824c6735ffb11049886be0))
* **mise:** Update tool zizmor (1.25.2 → 1.26.1) ([#105](https://github.com/home-operations/gatus-sidecar/issues/105)) ([f9c78c7](https://github.com/home-operations/gatus-sidecar/commit/f9c78c783bed70d1f08108996e69abe2714d1ce0))
* **renovate:** inherit shared toolchain + chart-docs presets ([#110](https://github.com/home-operations/gatus-sidecar/issues/110)) ([1cbe9c9](https://github.com/home-operations/gatus-sidecar/commit/1cbe9c958c8616c0b7c81f70016d3119a47c526f))

## [0.3.5](https://github.com/home-operations/gatus-sidecar/compare/0.3.4...0.3.5) (2026-06-18)


### Features

* **chart:** default the Deployment update strategy to Recreate ([#103](https://github.com/home-operations/gatus-sidecar/issues/103)) ([e099126](https://github.com/home-operations/gatus-sidecar/commit/e0991262150a29797123c953003502cb870d5850))

## [0.3.4](https://github.com/home-operations/gatus-sidecar/compare/0.3.3...0.3.4) (2026-06-18)


### Features

* **chart:** set the Service port to 8080 to match the container port ([#101](https://github.com/home-operations/gatus-sidecar/issues/101)) ([a9145eb](https://github.com/home-operations/gatus-sidecar/commit/a9145eba2789f9b9d8380358e94875022ffe7ab9))

## [0.3.3](https://github.com/home-operations/gatus-sidecar/compare/0.3.2...0.3.3) (2026-06-17)


### Miscellaneous Chores

* **mise:** update tool helm (4.2.1 → 4.2.2) ([#98](https://github.com/home-operations/gatus-sidecar/issues/98)) ([ba089e4](https://github.com/home-operations/gatus-sidecar/commit/ba089e4433071ffea2987e9fdd2a0d65df65e10c))

## [0.3.2](https://github.com/home-operations/gatus-sidecar/compare/0.3.1...0.3.2) (2026-06-15)


### Features

* **chart:** allow user-supplied initContainers ([#96](https://github.com/home-operations/gatus-sidecar/issues/96)) ([353ded2](https://github.com/home-operations/gatus-sidecar/commit/353ded28e396e0b37fb6c67c5b802790c1f80006))


### Miscellaneous Chores

* **mise:** update tool oxfmt (0.54.0 → 0.55.0) ([#94](https://github.com/home-operations/gatus-sidecar/issues/94)) ([4cd3710](https://github.com/home-operations/gatus-sidecar/commit/4cd37105ea34f468b1bd612c32e9b08ec8878c3a))

## [0.3.1](https://github.com/home-operations/gatus-sidecar/compare/0.3.0...0.3.1) (2026-06-15)


### Bug Fixes

* **chart:** align pod securityContext to uid/gid/fsGroup 65532 ([#93](https://github.com/home-operations/gatus-sidecar/issues/93)) ([7c356ff](https://github.com/home-operations/gatus-sidecar/commit/7c356ff6f6fcb33686b699c988be0eadee6ece47))


### Miscellaneous Chores

* **chart:** use the shared curl image for the helm test pod ([#89](https://github.com/home-operations/gatus-sidecar/issues/89)) ([7238948](https://github.com/home-operations/gatus-sidecar/commit/7238948ca0e059a50975faa80741eadf8cf1068f))

## [0.3.0](https://github.com/home-operations/gatus-sidecar/compare/0.2.2...0.3.0) (2026-06-14)


### ⚠ BREAKING CHANGES

* **chart:** use a single pod-level resources key (Pod.spec.resources) ([#87](https://github.com/home-operations/gatus-sidecar/issues/87))

### Features

* **chart:** use a single pod-level resources key (Pod.spec.resources) ([#87](https://github.com/home-operations/gatus-sidecar/issues/87)) ([3ef4971](https://github.com/home-operations/gatus-sidecar/commit/3ef49714724ce451b167f17e3038449beed60358))

## [0.2.2](https://github.com/home-operations/gatus-sidecar/compare/0.2.1...0.2.2) (2026-06-12)


### Features

* **chart:** support Deployment annotations on the gatus-sidecar chart ([#83](https://github.com/home-operations/gatus-sidecar/issues/83)) ([626831a](https://github.com/home-operations/gatus-sidecar/commit/626831a5de61f1f37103571897ca3a4f6450810b))

## [0.2.1](https://github.com/home-operations/gatus-sidecar/compare/0.2.0...0.2.1) (2026-06-12)


### Features

* **chart:** add gatus-sidecar chart bundling Gatus + the sidecar ([#79](https://github.com/home-operations/gatus-sidecar/issues/79)) ([b763322](https://github.com/home-operations/gatus-sidecar/commit/b7633229a8b3f6a5684932bf767824a0d30bba88))


### Bug Fixes

* **deps:** update kubernetes monorepo (v0.36.1 → v0.36.2) ([#80](https://github.com/home-operations/gatus-sidecar/issues/80)) ([c9f1bde](https://github.com/home-operations/gatus-sidecar/commit/c9f1bde6429e215be847f9ca1c4b53eee804a930))


### Miscellaneous Chores

* **mise:** update tool helm (4.2.0 → 4.2.1) ([#82](https://github.com/home-operations/gatus-sidecar/issues/82)) ([e7aa33f](https://github.com/home-operations/gatus-sidecar/commit/e7aa33f5ee4358b94ec07542751886d666fd9833))

## [0.2.0](https://github.com/home-operations/gatus-sidecar/compare/0.1.0...0.2.0) (2026-06-12)


### ⚠ BREAKING CHANGES

* **github-action:** Update action actions/create-github-app-token (v2.2.2 → v3.0.0) ([#48](https://github.com/home-operations/gatus-sidecar/issues/48))
* **github-action:** Update action docker/login-action (v3.7.0 → v4.0.0) ([#43](https://github.com/home-operations/gatus-sidecar/issues/43))
* **github-action:** Update action docker/setup-buildx-action (v3.12.0 → v4.0.0) ([#44](https://github.com/home-operations/gatus-sidecar/issues/44))
* **github-action:** Update action docker/metadata-action (v5.10.0 → v6.0.0) ([#45](https://github.com/home-operations/gatus-sidecar/issues/45))
* **github-action:** Update action docker/build-push-action (v6.19.2 → v7.0.0) ([#46](https://github.com/home-operations/gatus-sidecar/issues/46))
* **github-action:** Update GitHub Artifact Actions ([#40](https://github.com/home-operations/gatus-sidecar/issues/40))
* **github-action:** Update GitHub Artifact Actions (major) ([#28](https://github.com/home-operations/gatus-sidecar/issues/28))
* **github-action:** Update action actions/checkout (v5.0.1 → v6.0.0) ([#23](https://github.com/home-operations/gatus-sidecar/issues/23))
* **github-action:** Update action codex-/return-dispatch (v2.1.0 → v3.0.0) ([#25](https://github.com/home-operations/gatus-sidecar/issues/25))
* **github-action:** Update action golangci/golangci-lint-action (v8.0.0 → v9.0.0) ([#18](https://github.com/home-operations/gatus-sidecar/issues/18))
* **github-action:** Update GitHub Artifact Actions ([#14](https://github.com/home-operations/gatus-sidecar/issues/14))

### Features

* add build version ([#73](https://github.com/home-operations/gatus-sidecar/issues/73)) ([fdff804](https://github.com/home-operations/gatus-sidecar/commit/fdff804284706302cfa3ce52642b2baa109d7557))
* add guarded endpoints ([24d4e87](https://github.com/home-operations/gatus-sidecar/commit/24d4e876aa47312b23d029745c16b9492619e3f5))
* allow gateway-wide annotations ([7427eb3](https://github.com/home-operations/gatus-sidecar/commit/7427eb3dba1e1b26b70e107e1a3f079988b67351))
* allow gateway-wide annotations ([61f3ead](https://github.com/home-operations/gatus-sidecar/commit/61f3ead3f6eb4d2ef4ba27f9ed6ea78e20f6ada3))
* conditionally initialize controllers ([04d7b2a](https://github.com/home-operations/gatus-sidecar/commit/04d7b2ac0f968a028fb809856f9be281b81e674a))
* **container:** update image golang (1.25 → 1.26) ([#34](https://github.com/home-operations/gatus-sidecar/issues/34)) ([22ae55c](https://github.com/home-operations/gatus-sidecar/commit/22ae55cb0b91d7413af13c8a15dcc281636e98db))
* **deps:** update kubernetes packages (v0.34.3 → v0.35.0) ([#30](https://github.com/home-operations/gatus-sidecar/issues/30)) ([0b1c4d4](https://github.com/home-operations/gatus-sidecar/commit/0b1c4d4b553255aa9e1f98905b07ba4482651865))
* **deps:** update module k8s.io/client-go (v0.35.2 → v0.36.0) ([#58](https://github.com/home-operations/gatus-sidecar/issues/58)) ([6dab7a2](https://github.com/home-operations/gatus-sidecar/commit/6dab7a2b446c22519b59088e8fbb4ec7da307017))
* **deps:** update module sigs.k8s.io/gateway-api (v1.3.0 → v1.4.0) ([c9b092e](https://github.com/home-operations/gatus-sidecar/commit/c9b092eedb5912448fe97f2da14a1df1c62a02da))
* **deps:** update module sigs.k8s.io/gateway-api (v1.4.1 → v1.5.0) ([#41](https://github.com/home-operations/gatus-sidecar/issues/41)) ([ca65d79](https://github.com/home-operations/gatus-sidecar/commit/ca65d790b4d0fab8cd7f6f7ebee2dfb7c3572cdb))
* feats for onedr0p ([1fe2307](https://github.com/home-operations/gatus-sidecar/commit/1fe230721c1740646c45507892ed32d935065a51))
* fix up guarded endpoints ([02b6c9e](https://github.com/home-operations/gatus-sidecar/commit/02b6c9e184aa314cda695f8dbdfa7930a5cc2a77))
* implement state manager ([2cfde74](https://github.com/home-operations/gatus-sidecar/commit/2cfde7458e710e15a287f41cf4bb5575edcb05f5))
* implement state manager ([d7fe133](https://github.com/home-operations/gatus-sidecar/commit/d7fe1331f7ffb18a35f45c5a876a228d0cb07fb5))
* **mise:** update tool oxfmt (0.52.0 → 0.53.0) ([5d8d78a](https://github.com/home-operations/gatus-sidecar/commit/5d8d78ae5e95327f3205b5f7cf4beb93d6263e61))
* **mise:** update tool oxfmt (0.53.0 → 0.54.0) ([#75](https://github.com/home-operations/gatus-sidecar/issues/75)) ([28e1908](https://github.com/home-operations/gatus-sidecar/commit/28e19087e33bf5e3105fd730062bbdd3d0d69c27))
* per-resource path: directive and --probe-paths flag ([#65](https://github.com/home-operations/gatus-sidecar/issues/65)) ([02f2e31](https://github.com/home-operations/gatus-sidecar/commit/02f2e3106b93fd1d5a3879cbde39d23d8ffa1676))
* rewrite, path-aware URLs, name prefixes, multi-value filters ([#62](https://github.com/home-operations/gatus-sidecar/issues/62)) ([8373935](https://github.com/home-operations/gatus-sidecar/commit/83739354f9cafeec7c8babcd180983267a4d41da))


### Bug Fixes

* better write detection ([ded9570](https://github.com/home-operations/gatus-sidecar/commit/ded95707a0d7b3b1eb816e93a9af230f1dbe4c9e))
* **ci:** disable sbom-action release asset upload to avoid 403 ([6b3bef6](https://github.com/home-operations/gatus-sidecar/commit/6b3bef644fc809b5a5ffd3b31b619b7a1d6c66e2))
* **deps:** update kubernetes monorepo (v0.36.0 → v0.36.1) ([#60](https://github.com/home-operations/gatus-sidecar/issues/60)) ([a6479d3](https://github.com/home-operations/gatus-sidecar/commit/a6479d33f7c3f49b234c4d2e93c2c3d72df76c6c))
* **deps:** update kubernetes packages (v0.34.1 → v0.34.2) ([#20](https://github.com/home-operations/gatus-sidecar/issues/20)) ([e25bffb](https://github.com/home-operations/gatus-sidecar/commit/e25bffb29a5853f31c19ddbdeb49c9d324bcb02d))
* **deps:** update kubernetes packages (v0.34.2 → v0.34.3) ([#27](https://github.com/home-operations/gatus-sidecar/issues/27)) ([23fe6d4](https://github.com/home-operations/gatus-sidecar/commit/23fe6d4dc079901331042d9a38e481871ce5b76c))
* **deps:** update kubernetes packages (v0.35.0 → v0.35.1) ([#35](https://github.com/home-operations/gatus-sidecar/issues/35)) ([35abd0d](https://github.com/home-operations/gatus-sidecar/commit/35abd0daa1dec6c178002a6d52ed98b1ca9aef18))
* **deps:** update kubernetes packages (v0.35.1 → v0.35.2) ([#42](https://github.com/home-operations/gatus-sidecar/issues/42)) ([6fd850b](https://github.com/home-operations/gatus-sidecar/commit/6fd850b06ce6d05e3b111f67ac430db14b3f28d8))
* **deps:** update module sigs.k8s.io/gateway-api (v1.4.0 → v1.4.1) ([#26](https://github.com/home-operations/gatus-sidecar/issues/26)) ([f2e117b](https://github.com/home-operations/gatus-sidecar/commit/f2e117badadb69de28ed88daa3421d87088ef6bc))
* **deps:** update module sigs.k8s.io/gateway-api (v1.5.0 → v1.5.1) ([#47](https://github.com/home-operations/gatus-sidecar/issues/47)) ([1863fa6](https://github.com/home-operations/gatus-sidecar/commit/1863fa6eba280b54680b0e7a228b3703f0933d05))
* don't skip protocol when domain starts with http ([#39](https://github.com/home-operations/gatus-sidecar/issues/39)) ([49ac534](https://github.com/home-operations/gatus-sidecar/commit/49ac5347de0ea6c5c01ae5dbfc459ca66f29caaf))
* last things ([4662a29](https://github.com/home-operations/gatus-sidecar/commit/4662a29d0b060113b50e0a1d401fdd77f711f4a5))
* **mise:** update tool go (1.26.3 → 1.26.4) ([c9552f7](https://github.com/home-operations/gatus-sidecar/commit/c9552f7632e3afcb0b307a793a33a6b966ea17a4))
* **mise:** update tool lefthook (2.1.8 → 2.1.9) ([bf4d840](https://github.com/home-operations/gatus-sidecar/commit/bf4d8409a76c3933f7b58992b2f2d2fb6ffd58d5))
* opps ([53145b1](https://github.com/home-operations/gatus-sidecar/commit/53145b11d60982efce901879e618e8ddb48aeeda))
* **README:** details ([#32](https://github.com/home-operations/gatus-sidecar/issues/32)) ([bdff1d7](https://github.com/home-operations/gatus-sidecar/commit/bdff1d73a21fa2d7abfac5b1126c6eba650ec5d0))


### Miscellaneous Chores

* a very fat refactor ([d3fde22](https://github.com/home-operations/gatus-sidecar/commit/d3fde22f0da3914147ddd3749c949b084982e5f0))
* add mise lockfile and update hooks ([ce2675d](https://github.com/home-operations/gatus-sidecar/commit/ce2675db72afe9c15af0fa347cffc164ddd4ed75))
* add mise, release-please, fix lints ([cc51d07](https://github.com/home-operations/gatus-sidecar/commit/cc51d07e329b39fc9f60a2ec39d1967497b31170))
* clean up args ([fe80f4c](https://github.com/home-operations/gatus-sidecar/commit/fe80f4cc6c8564da8aea6ec8eef8282acbe65e46))
* consolidation and standardization ([8462956](https://github.com/home-operations/gatus-sidecar/commit/8462956aa49c8f3d944b1dc6d0750526e7548211))
* extend lefthook from .github and split editorconfig ([068665e](https://github.com/home-operations/gatus-sidecar/commit/068665eccde857fe2f64860de491880b4ceeccb9))
* fail hard if you derp args ([1dbb9e8](https://github.com/home-operations/gatus-sidecar/commit/1dbb9e8bed7fb9c0512fe237deeda8044cc05ea0))
* fix imports ([7e55f5d](https://github.com/home-operations/gatus-sidecar/commit/7e55f5db4c6e93b75a0599e62c90555928053320))
* implement oxfmt ([8976e28](https://github.com/home-operations/gatus-sidecar/commit/8976e28671bddd50dc84b49fe8d43cffc1433673))
* **main:** release 0.0.15 ([#61](https://github.com/home-operations/gatus-sidecar/issues/61)) ([e6df63c](https://github.com/home-operations/gatus-sidecar/commit/e6df63cd3850be6c9bce78cf2d990087d1863eac))
* **main:** release 0.0.16 ([#63](https://github.com/home-operations/gatus-sidecar/issues/63)) ([271416d](https://github.com/home-operations/gatus-sidecar/commit/271416d1e33de22d7ba972fea49d079eb49cb869))
* **main:** release 0.0.17 ([#66](https://github.com/home-operations/gatus-sidecar/issues/66)) ([dd04a7a](https://github.com/home-operations/gatus-sidecar/commit/dd04a7ad99b2d90c9b4140eed1c117687178308e))
* **main:** release 0.0.18 ([#68](https://github.com/home-operations/gatus-sidecar/issues/68)) ([294d8a4](https://github.com/home-operations/gatus-sidecar/commit/294d8a4b8b1d572ebbdfc1384223bdc73613a909))
* **main:** release 0.0.19 ([#69](https://github.com/home-operations/gatus-sidecar/issues/69)) ([8e231b4](https://github.com/home-operations/gatus-sidecar/commit/8e231b47de962655d3240364a8bdd1546d983d57))
* **main:** release 0.1.0 ([#71](https://github.com/home-operations/gatus-sidecar/issues/71)) ([cfd8c2a](https://github.com/home-operations/gatus-sidecar/commit/cfd8c2accd5fe612dc2f4271437c5bb12e0165fa))
* more small feats ([0b3bf28](https://github.com/home-operations/gatus-sidecar/commit/0b3bf28af4e36ea3c692bc3c219c5c2221239137))
* more small feats 2 ([9be9d44](https://github.com/home-operations/gatus-sidecar/commit/9be9d447ab02b690b0e896aedd71cc95ee66855a))
* more standardizing ([b1ecb7b](https://github.com/home-operations/gatus-sidecar/commit/b1ecb7be3bc5d58ee255c7fd69a87f99e7fd9928))
* move mise to mise folder ([405fb5c](https://github.com/home-operations/gatus-sidecar/commit/405fb5c3c74bc328d147fcb4d1cdb09c2e282eeb))
* move to scratch ([d89b92c](https://github.com/home-operations/gatus-sidecar/commit/d89b92caf1db71ea0c3b0896931de1f59ac59342))
* opps ([27ee31c](https://github.com/home-operations/gatus-sidecar/commit/27ee31c654478288c955ab4ae19518fe3fbf9e41))
* refactor ([6df5faf](https://github.com/home-operations/gatus-sidecar/commit/6df5faf991e8616ad8a51ef703c2e95111b3e1f4))
* refactor renovate workflow to use GitHub CLI ([ef9afb3](https://github.com/home-operations/gatus-sidecar/commit/ef9afb39e45d659aee4db0b35211782fe9752d90))
* remove 'Contents' section from README ([ba7f15a](https://github.com/home-operations/gatus-sidecar/commit/ba7f15a1faa5995ac67ee3d0e780e8efd72faae4))
* remove default draft-pull-request from release-please config ([f0f86dd](https://github.com/home-operations/gatus-sidecar/commit/f0f86dd2285c9b257823c09041b1ebeed16357c0))
* some nits ([4b66c73](https://github.com/home-operations/gatus-sidecar/commit/4b66c734d1ad7df7b9de79d45a7c07d4112e9508))
* some nits ([e8690f3](https://github.com/home-operations/gatus-sidecar/commit/e8690f3d4c26bce26457297a6f6964b3af994b9d))
* update go ([e68ed68](https://github.com/home-operations/gatus-sidecar/commit/e68ed683521d1ce368c5d035ce12ec00d285c1c4))
* update go 1.26 ([6faafd3](https://github.com/home-operations/gatus-sidecar/commit/6faafd33217900e119376f1f8c8e4c369903d1af))
* update mise lockfile ([fb9f3c8](https://github.com/home-operations/gatus-sidecar/commit/fb9f3c82f6da66dd0ddf1a9b12bb4e4d272a744b))
* update readme ([9955d06](https://github.com/home-operations/gatus-sidecar/commit/9955d061551e690212bca9e5e399ca3b99b258ae))
* update readme ([375d375](https://github.com/home-operations/gatus-sidecar/commit/375d375bbe79c6f2e2705e90d9d377ea68489520))
* update readme ([f0ec36e](https://github.com/home-operations/gatus-sidecar/commit/f0ec36e7ffd73d07d39661215669c6d521679cef))
* update readme ([4090c64](https://github.com/home-operations/gatus-sidecar/commit/4090c642c7b4cf8c87d0aad71edf62dc4600d4fb))
* update rlspls workflow name ([4585d37](https://github.com/home-operations/gatus-sidecar/commit/4585d3749682c2b21358b0390e3ca987647e2502))
* update test workflow ([f3bb3d9](https://github.com/home-operations/gatus-sidecar/commit/f3bb3d9190ad40e45294cb863e12a4555068f946))


### Code Refactoring

* data-driven kind registry, scoped logging, test hardening ([#70](https://github.com/home-operations/gatus-sidecar/issues/70)) ([cce0eb4](https://github.com/home-operations/gatus-sidecar/commit/cce0eb4ff6f24d66ebb22bd18cdd28f7179d4e32))
* tighten hot paths and tidy tests ([#67](https://github.com/home-operations/gatus-sidecar/issues/67)) ([7916c12](https://github.com/home-operations/gatus-sidecar/commit/7916c12f9ed83933fc05c52a51f172de7e043743))


### Continuous Integration

* **github-action:** Update action actions/checkout (v5.0.1 → v6.0.0) ([#23](https://github.com/home-operations/gatus-sidecar/issues/23)) ([73f10e5](https://github.com/home-operations/gatus-sidecar/commit/73f10e58b891d00184a1d2723f2c66c376e46298))
* **github-action:** Update action actions/create-github-app-token (v2.2.2 → v3.0.0) ([#48](https://github.com/home-operations/gatus-sidecar/issues/48)) ([0ba7c8f](https://github.com/home-operations/gatus-sidecar/commit/0ba7c8ffecec7643fdd96c0561a8b645d7e122b3))
* **github-action:** Update action codex-/return-dispatch (v2.1.0 → v3.0.0) ([#25](https://github.com/home-operations/gatus-sidecar/issues/25)) ([8f47a41](https://github.com/home-operations/gatus-sidecar/commit/8f47a41987fa4c28343a60ed2e0686ec9dd55e1a))
* **github-action:** Update action docker/build-push-action (v6.19.2 → v7.0.0) ([#46](https://github.com/home-operations/gatus-sidecar/issues/46)) ([d201e5f](https://github.com/home-operations/gatus-sidecar/commit/d201e5fa66c9c155b3558063f715ba3a5218d320))
* **github-action:** Update action docker/login-action (v3.7.0 → v4.0.0) ([#43](https://github.com/home-operations/gatus-sidecar/issues/43)) ([df026fe](https://github.com/home-operations/gatus-sidecar/commit/df026feee07c1288620fcc42e8d81364a230b2a0))
* **github-action:** Update action docker/metadata-action (v5.10.0 → v6.0.0) ([#45](https://github.com/home-operations/gatus-sidecar/issues/45)) ([5218af4](https://github.com/home-operations/gatus-sidecar/commit/5218af40181e56dbaa469ee31816db3d3cd51d03))
* **github-action:** Update action docker/setup-buildx-action (v3.12.0 → v4.0.0) ([#44](https://github.com/home-operations/gatus-sidecar/issues/44)) ([481275d](https://github.com/home-operations/gatus-sidecar/commit/481275da738718d15fb063d0d6e535dda820d1d4))
* **github-action:** Update action golangci/golangci-lint-action (v8.0.0 → v9.0.0) ([#18](https://github.com/home-operations/gatus-sidecar/issues/18)) ([84b10f0](https://github.com/home-operations/gatus-sidecar/commit/84b10f0d9ce3657bef3bea8ed7f76aa51fa2df21))
* **github-action:** Update GitHub Artifact Actions ([#14](https://github.com/home-operations/gatus-sidecar/issues/14)) ([a759a37](https://github.com/home-operations/gatus-sidecar/commit/a759a371530fa4fc8e2e9ee03c788fa38b0b6a38))
* **github-action:** Update GitHub Artifact Actions ([#40](https://github.com/home-operations/gatus-sidecar/issues/40)) ([f6e8685](https://github.com/home-operations/gatus-sidecar/commit/f6e86851598e97238a7d4f8684736720464cb800))
* **github-action:** Update GitHub Artifact Actions (major) ([#28](https://github.com/home-operations/gatus-sidecar/issues/28)) ([3b1bf00](https://github.com/home-operations/gatus-sidecar/commit/3b1bf00025804508b4c48f8013f676f4127c3f9b))

## [0.1.0](https://github.com/home-operations/gatus-sidecar/compare/0.0.19...0.1.0) (2026-06-06)


### Features

* add build version ([#73](https://github.com/home-operations/gatus-sidecar/issues/73)) ([fdff804](https://github.com/home-operations/gatus-sidecar/commit/fdff804284706302cfa3ce52642b2baa109d7557))
* **mise:** update tool oxfmt (0.52.0 → 0.53.0) ([5d8d78a](https://github.com/home-operations/gatus-sidecar/commit/5d8d78ae5e95327f3205b5f7cf4beb93d6263e61))


### Bug Fixes

* **mise:** update tool go (1.26.3 → 1.26.4) ([c9552f7](https://github.com/home-operations/gatus-sidecar/commit/c9552f7632e3afcb0b307a793a33a6b966ea17a4))


### Miscellaneous Chores

* move mise to mise folder ([405fb5c](https://github.com/home-operations/gatus-sidecar/commit/405fb5c3c74bc328d147fcb4d1cdb09c2e282eeb))
* remove 'Contents' section from README ([ba7f15a](https://github.com/home-operations/gatus-sidecar/commit/ba7f15a1faa5995ac67ee3d0e780e8efd72faae4))
* update mise lockfile ([fb9f3c8](https://github.com/home-operations/gatus-sidecar/commit/fb9f3c82f6da66dd0ddf1a9b12bb4e4d272a744b))
* update rlspls workflow name ([4585d37](https://github.com/home-operations/gatus-sidecar/commit/4585d3749682c2b21358b0390e3ca987647e2502))

## [0.0.19](https://github.com/home-operations/gatus-sidecar/compare/0.0.18...0.0.19) (2026-06-01)


### Bug Fixes

* **mise:** update tool lefthook (2.1.8 → 2.1.9) ([bf4d840](https://github.com/home-operations/gatus-sidecar/commit/bf4d8409a76c3933f7b58992b2f2d2fb6ffd58d5))


### Miscellaneous Chores

* implement oxfmt ([8976e28](https://github.com/home-operations/gatus-sidecar/commit/8976e28671bddd50dc84b49fe8d43cffc1433673))
* remove default draft-pull-request from release-please config ([f0f86dd](https://github.com/home-operations/gatus-sidecar/commit/f0f86dd2285c9b257823c09041b1ebeed16357c0))


### Code Refactoring

* data-driven kind registry, scoped logging, test hardening ([#70](https://github.com/home-operations/gatus-sidecar/issues/70)) ([cce0eb4](https://github.com/home-operations/gatus-sidecar/commit/cce0eb4ff6f24d66ebb22bd18cdd28f7179d4e32))

## [0.0.18](https://github.com/home-operations/gatus-sidecar/compare/0.0.17...0.0.18) (2026-05-21)


### Code Refactoring

* tighten hot paths and tidy tests ([#67](https://github.com/home-operations/gatus-sidecar/issues/67)) ([7916c12](https://github.com/home-operations/gatus-sidecar/commit/7916c12f9ed83933fc05c52a51f172de7e043743))

## [0.0.17](https://github.com/home-operations/gatus-sidecar/compare/0.0.16...0.0.17) (2026-05-21)


### Features

* per-resource path: directive and --probe-paths flag ([#65](https://github.com/home-operations/gatus-sidecar/issues/65)) ([02f2e31](https://github.com/home-operations/gatus-sidecar/commit/02f2e3106b93fd1d5a3879cbde39d23d8ffa1676))

## [0.0.16](https://github.com/home-operations/gatus-sidecar/compare/0.0.15...0.0.16) (2026-05-21)


### Features

* rewrite, path-aware URLs, name prefixes, multi-value filters ([#62](https://github.com/home-operations/gatus-sidecar/issues/62)) ([8373935](https://github.com/home-operations/gatus-sidecar/commit/83739354f9cafeec7c8babcd180983267a4d41da))

## [0.0.15](https://github.com/home-operations/gatus-sidecar/compare/0.0.14...0.0.15) (2026-05-20)


### Bug Fixes

* **deps:** update kubernetes monorepo (v0.36.0 → v0.36.1) ([#60](https://github.com/home-operations/gatus-sidecar/issues/60)) ([a6479d3](https://github.com/home-operations/gatus-sidecar/commit/a6479d33f7c3f49b234c4d2e93c2c3d72df76c6c))


### Miscellaneous Chores

* add mise lockfile and update hooks ([ce2675d](https://github.com/home-operations/gatus-sidecar/commit/ce2675db72afe9c15af0fa347cffc164ddd4ed75))
* add mise, release-please, fix lints ([cc51d07](https://github.com/home-operations/gatus-sidecar/commit/cc51d07e329b39fc9f60a2ec39d1967497b31170))
* consolidation and standardization ([8462956](https://github.com/home-operations/gatus-sidecar/commit/8462956aa49c8f3d944b1dc6d0750526e7548211))
* extend lefthook from .github and split editorconfig ([068665e](https://github.com/home-operations/gatus-sidecar/commit/068665eccde857fe2f64860de491880b4ceeccb9))
* more standardizing ([b1ecb7b](https://github.com/home-operations/gatus-sidecar/commit/b1ecb7be3bc5d58ee255c7fd69a87f99e7fd9928))
