# Changelog

## Unreleased

- fix: release binaries are no longer built with coverage instrumentation; it was meant for e2e test builds only

## v1.4.9

### Dependency updates

- Go 1.26.0 → 1.27.0
- github.com/cenkalti/backoff/v5 v5.0.3 (removed)
- github.com/emicklei/go-restful/v3 v3.13.0 (removed)
- github.com/fxamacker/cbor/v2 v2.9.2 → v2.9.4
- github.com/go-openapi/jsonpointer v1.0.1 → v1.0.2
- github.com/go-openapi/jsonreference v1.0.1 → v1.0.2
- github.com/go-openapi/swag/* v0.29.2 (removed) (8 modules)
- github.com/json-iterator/go v1.1.12 (removed)
- github.com/klauspost/compress v1.20.5 → v1.21.0
- github.com/moby/moby/api v1.57.0 → v1.57.1
- github.com/modern-go/concurrent v0.0.0-20180306012644-bacd9c7ef1dd (removed)
- github.com/modern-go/reflect2 v1.0.3-0.20250322232337-35a7c28c31ee (removed)
- github.com/steadybit/action-kit/go/action_kit_test v1.4.17 → v1.4.19
- github.com/steadybit/extension-kit v1.13.4 → v1.13.7
- go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp v0.72.0 → v0.73.0
- go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc v1.47.0 → v1.48.0
- go.opentelemetry.io/proto/otlp v1.11.1 → v1.12.0
- golang.org/x/oauth2 v0.36.0 → v0.37.0
- golang.org/x/time v0.15.0 → v0.16.0
- google.golang.org/genproto/* v0.0.0-20261202194610-22e8acf14972 → v0.0.0-20261208174415-ec42e8b014cb (2 modules)
- k8s.io/api v0.37.4 → v0.38.0
- k8s.io/apimachinery v0.37.4 → v0.38.0
- k8s.io/client-go v0.37.4 → v0.38.0
- k8s.io/kube-openapi v0.0.0-20260721132016-d427ff9ee9ad → v0.0.0-20261014044854-ca3452a79603
- k8s.io/streaming v0.37.4 → v0.38.0
- sigs.k8s.io/structured-merge-diff/v6 v6.4.2 (removed)
- sigs.k8s.io/structured-merge-diff/v7 v7.0.1 (added)

## v1.4.8

### Dependency updates

- github.com/steadybit/discovery-kit/go/discovery_kit_api v1.8.0 → v1.9.0
- golang.org/x/crypto v0.59.0 → v0.61.0
- golang.org/x/net v0.63.0 → v0.65.0
- golang.org/x/term v0.48.0 → v0.49.0
- golang.org/x/text v0.44.0 → v0.45.0
- k8s.io/api v0.37.3 → v0.37.4
- k8s.io/apimachinery v0.37.3 → v0.37.4
- k8s.io/client-go v0.37.3 → v0.37.4
- k8s.io/streaming v0.37.3 → v0.37.4
- runc v1.6.0 → v1.6.1

## v1.4.7

- chore(deps): bump golang.org/x/sys from 0.50.0 to 0.51.0

## v1.4.6

- chore(deps): bump github.com/getkin/kin-openapi to v0.154.0

## v1.4.5

_Not published: the release build failed the Snyk check on github.com/getkin/kin-openapi v0.153.0. These changes ship with v1.4.6._

- chore: fail prepare when the attack callback port cannot be opened
- ci: build, test and Snyk-scan with Go 1.27
- fix: double quotes instead of single quotes in texts users read (#514)
- fix: sentence case for all user-visible labels, following the [wording guide](https://github.com/steadybit/extension-kit/blob/main/docs/wording.md)
- fix: sentence case for all user-visible texts (#513)
- fix: texts quote values and labels with double quotes instead of single quotes

## v1.4.4

- chore(deps): bump extension-kit to v1.13.1 and discovery-kit SDK to v1.5.1
- chore(deps): bump github.com/shirou/gopsutil/v4 from 4.26.10 to 4.26.11
- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_commons
- chore(deps): bump k8s.io/client-go from 0.37.2 to 0.37.3
- chore(deps): update action_kit_sdk to v1.4.3 and discovery_kit_sdk to v1.5.2
- chore(deps): update discovery_kit_sdk to v1.5.3
- chore(deps): update discovery_kit_sdk to v1.6.0
- chore: report a refused plugin load instead of a timeout
- chore: stop passing the unused token to ghcr-cleanup (#503)

## v1.4.3

- chore(deps): bump golang.org/x/net from 0.62.0 to 0.63.0
- chore(deps): update runc to v1.6.0
- chore: ignore CVE-2026-39821 for runc until a stable release bumps golang.org/x/net (#501)
- chore: remove invalid artifacthub.io/images annotation

## v1.4.2

- chore(deps): bump github.com/moby/moby/api from 1.56.1 to 1.57.0
- chore(deps): bump the steadybit group with 3 updates

## v1.4.1

- chore: update runc to v1.5.3
- ci: CLA check with a GitHub App token (#494)
- ci: SonarQube Cloud analysis without a stored token (#495)
- ci: restart prod demo after a release (#497)
- ci: restart test environments with an app token (#496)

## v1.4.0

- chore(deps): bump github.com/shirou/gopsutil/v4 from 4.26.9 to 4.26.10
- chore(deps): bump github.com/testcontainers/testcontainers-go
- chore(deps): bump golang.org/x/net from 0.61.0 to 0.62.0
- chore(deps): bump golang.org/x/sys from 0.49.0 to 0.50.0
- chore(deps): bump helm/chart-releaser-action from 1.7.0 to 1.8.0
- chore(deps): bump helm/chart-releaser-action from 1.8.0 to 1.9.0
- chore(deps): bump k8s.io/apimachinery from 0.37.1 to 0.37.2
- chore(deps): bump k8s.io/client-go from 0.37.1 to 0.37.2
- chore(deps): bump org.json:json from 20250517 to 20260719 in /javaagents
- chore(deps): bump the steadybit group with 2 updates
- chore(deps): bump the steadybit group with 3 updates
- chore: update crun to 1.30.1 and add CVE-2026-78661 to trivyignore
- ci: bump npm to 12.2.2 and semver to 7.8.6 for the chart version bump
- ci: run Snyk through extension-kit's setup-snyk action
- feat: show "Fail if Class or Method Is Missing" below the method of Java method attacks
- feat: show Jitter and Failure Types of the JVM attacks directly
- feat: show what decides which calls a JVM attack hits in a Traffic Filter group
- feat: the JVM attacks show their optional filters, including the erroneous call rate, in a "Traffic Filter" group on platforms that support parameter groups; Jitter, Failure Types and "Fail if Class or Method Is Missing" (formerly "Validate class and method name") are shown directly
- fix(deps): bump byte-buddy to 1.18.17 to instrument Java 27 targets
- fix: an attack now fails when the bytecode instrumentation of a target class raises an error, instead of running without any effect
- fix: attacks had no effect on JVMs running Java 27, while the action still reported a successful start
- fix: fail attacks when the bytecode transformation raises an error
- fix: inject http client status classes without Unsafe on Java 26+
- fix: only fail attacks on instrumentation errors of their target types
- fix: relocate the multi-release classes of the shaded byte-buddy
- fix: the HTTP client status attack could not inject its response classes on JVMs running Java 26 or newer, where `sun.misc.Unsafe` is disabled
- fix: tolerate classes that are already injected without Unsafe

## v1.3.11

- chore(deps): bump github.com/KimMachineGun/automemlimit
- chore(deps): bump github.com/dimchansky/utfbom from 1.1.1 to 1.2.0
- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_commons
- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- chore(deps): bump github.com/steadybit/extension-kit

## v1.3.10

- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_commons
- chore(deps): update runc to v1.5.2

## v1.3.9

- chore(deps): bump helm/chart-testing-action from 2.8.0 to 2.9.0

## v1.3.8

- chore(deps): bump golang.org/x/net to v0.61.0
- chore: add go stdlib CVEs to trivyignore for runc

## v1.3.7

- chore(deps): bump github.com/moby/moby/api from 1.56.0 to 1.56.1
- chore(deps): bump github.com/shirou/gopsutil/v4 from 4.26.8 to 4.26.9

## v1.3.6

- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- chore(deps): bump k8s.io/client-go from 0.37.0 to 0.37.1

## v1.3.5

- chore(deps): bump extensionlib to ^1.5.5
- chore(deps): bump golang.org/x/net from 0.58.0 to 0.59.0
- chore: remove fixed cves
- feat: initialize OpenTelemetry tracing (#461)
- fix(linuxpkg): require libcap by name, not by sbin path (#460)

## v1.3.4

- chore(deps): bump github.com/KimMachineGun/automemlimit from 0.7.5 to 1.0.0
- chore(deps): bump github.com/moby/moby/api from 1.55.0 to 1.56.0
- chore(deps): bump github.com/shirou/gopsutil/v4 from 4.26.7 to 4.26.8
- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_commons
- chore: remove fixed CVEs from ignore list

## v1.3.3

- chore(deps): bump actions/setup-java from 5 to 6
- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- chore(deps): bump k8s.io/client-go from 0.36.4 to 0.37.0

## v1.3.2

- chore(deps): bump docker/setup-buildx-action from 3 to 4
- chore(deps): bump github.com/moby/go-archive from 0.2.0 to 0.3.0
- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_commons
- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- chore(deps): bump github.com/stretchr/testify from 1.12.0 to 1.12.1
- chore(deps): bump github.com/testcontainers/testcontainers-go
- chore(deps): bump golang from 1.26-trixie to 1.27-trixie
- chore(deps): bump k8s.io/client-go from 0.36.3 to 0.36.4
- chore(deps): bump steadybit kits and drop Go patch pin (#439)
- chore(deps): float Go on 1.26.x in the standalone setup-go step
- chore(linuxpkg): drop the unused procps dependency (#441)
- chore: bump runc to v1.5.1 and crun to 1.29.1 (#440)
- ci: add --ignore-scripts to npm tool installs (Sonar) (#438)
- ci: migrate to npm 12 (#434)
- ci: pin npm to 12.0.2 to satisfy Sonar dependency pinning (#437)

## v1.3.1

- chore(deps): bump github.com/shirou/gopsutil/v4 from 4.26.6 to 4.26.7
- feat: support filtering targets out of discovery

## v1.3.0

- Add on-demand JVM attack support matrix suite (BM-13107) (#424)
- chore(deps): bump actions/setup-go from 6 to 7
- chore(deps): bump actions/setup-go from 6 to 7 (#422)
- chore(deps): bump actions/setup-python from 6 to 7
- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_commons
- chore(deps): bump k8s.io/client-go from 0.36.2 to 0.36.3
- chore(deps): update dependencies
- fix(agent): support HTTP-client status injection on Spring Framework 6+ (#426)
- fix(matrix): warm the endpoint before the baseline probe (#427)
- test(jvm): run the minikube e2e against the in-repo sample (#425)

## v1.2.20

- chore: run audit job on free ubuntu-latest runner (#420)
- ci: skip build on .trivyignore.yml-only changes [skip ci]

## v1.2.19

- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_commons
- chore(deps): bump go to 1.26.5 (#415)
- chore(deps): bump golang.org/x/net from 0.56.0 to 0.57.0
- chore(deps): bump golang.org/x/sys from 0.46.0 to 0.47.0
- refactor: register extension index via exthttp.RegisterRevisionedHandler (#416)

## v1.2.18

- chore(deps): bump actions/checkout from 6 to 7
- chore(deps): bump github.com/shirou/gopsutil/v4 from 4.26.5 to 4.26.6
- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_commons
- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_sdk
- chore(deps): bump github.com/steadybit/discovery-kit/go/discovery_kit_sdk
- chore(deps): bump github.com/steadybit/extension-kit
- chore(deps): bump golang.org/x/net from 0.55.0 to 0.56.0
- chore(deps): bump k8s.io/api from 0.36.1 to 0.36.2
- chore(deps): bump k8s.io/apimachinery from 0.36.1 to 0.36.2
- chore(deps): bump k8s.io/client-go from 0.36.1 to 0.36.2
- chore(deps): runc 1.4.3
- chore: add Claude Code workflows (#406)
- chore: silence SonarQube finding on secrets: inherit in Claude workflows
- feat: lower `oom_score_adj` on startup via extension-kit's `extruntime.AdjustOOMScoreAdj()` to avoid being killed by the node OOM killer. The extension sets it directly using the `cap_sys_resource` file capability (default `-998`, configurable via `STEADYBIT_EXTENSION_OOM_SCORE_ADJ`).
- feat: lower oom_score_adj on startup via extension-kit (#402)
- fix(chart): make javaagent jars readable across SELinux MCS boundaries on OpenShift (#409)
- fix(chart): on OpenShift, run the extension pod with an MCS-category-less SELinux level (`s0`) so target JVMs can read the mounted javaagent jars. Without this, SELinux denies the agent jar read (each namespace gets distinct MCS categories) and attacks fail with "connection not found". The SCC pins the level via `seLinuxContext: MustRunAs`; override via `podSecurityContext.seLinuxOptions` (mirrored into the SCC).
- fix: missing-circuit-breaker and missing-timeout accumulated wrong entries (#405)
- fix: propagate the underlying error when stopping an action fails, instead of returning a bare "Failed to stop action"
- fix: propagate underlying error when stopping an action fails (#408)

## v1.2.17

- chore(deps): bump github.com/shirou/gopsutil/v4 from 4.26.4 to 4.26.5
- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_commons
- chore(deps): bump golang.org/x/net from 0.54.0 to 0.55.0
- chore(deps): bump golang.org/x/sys from 0.44.0 to 0.45.0
- chore(deps): bump golang.org/x/sys from 0.45.0 to 0.46.0
- chore: bump runc/crun and update trivyignore
- chore: update to go 1.26.4
- feat: add weekly auto patch-release workflow

## v1.2.16

- Support discovery group attribute via `STEADYBIT_EXTENSION_DISCOVERY_GROUP` env var (or `discovery.group` Helm value) — when set, the extension adds `steadybit.group=<value>` to every discovered target
- Update dependencies

## v1.2.15

- Bump Go to 1.26.3
- Update dependencies

## v1.2.14

- Bump Go to 1.25.9

## v1.2.13

- Update dependencies

## v1.2.12

- Use target query to narrow down attack targets
- Change Spring based attack labels
- Support if-none-match for the extension list endpoint
- feat(chart): split image.name into image.registry + image.name
- Support global.priorityClassName
- Update dependencies

## v1.2.11

- Update dependencies

## v1.2.10

- fix: regression on EKS not finding runc

## v1.2.9

- fix: prevent pickiung up JAVA_TOOL_OPTIONS when using crun

## v1.2.8

- Update dependencies

## v1.2.7

- Update dependencies

## v1.2.6

- Update dependencies

## v1.2.5

- Support Spring Path Patterns for HTTP Client attacks
- Update dependencies

## v1.2.4

- Update dependencies

## v1.2.3

- Updated dependencies

## v1.2.2

- Update dependencies
- Fix: JVM processes are lost in discovery when wall clock changes

## v1.2.1

- Update dependencies
## v1.2.1

- Update dependencies

## v1.2.0
- Breaking Change: Remove unreliable capturing of application context for spring boot applications
- Fix: more reliable discovery for jvm processes

## v1.1.11

- Set new `Technology` property in extension description
- Update dependencies (go 1.23)

## v1.1.10

- JVM excludes via vm arguments (like `steadybit.agent.disable-jvm-attachment`) are working again
- Option to validate user provided class and method name for "Java Method Delay" and" "Java Method Exception" attacks
- Align method parameter of "Controller Exception" and "Controller Delay" to "HTTP Client Status" and accept multiple values
- Change default value for "jitter" in all "Delay" attacks to false
- Fix graceful shutdown

## v1.1.8

- Update dependencies (go 1.22)
- Added namespace label to jvm-instance

## v1.1.7

- update dependencies

## v1.1.6

- update dependencies

## v1.1.5

- feat: add host.domainname attribute containing the host FQDN

## v1.1.4

- update dependencies

## v1.1.4

- update dependencies

## v1.1.3

- update dependencies

## v1.1.2

- update dependencies

## v1.1.1

- update dependencies

## v1.1.0

- Renamed application name to instance

## v1.0.13

- Removed jvm advice
- Fixed flaky spring discovery

## v1.0.12

- Update dependencies

## v1.0.11

- Enrich `application.name` to `container` targets
- Fixed `container-to-jvm` enrichment
- Update dependencies
- Prepared jvm advice

## v1.0.10

- Possibility to exclude attributes from discovery

## v1.0.9

- Improve process discovery
- Add enrichment rules for AWS attributes

## v1.0.8

- Improve process discovery
- Add enrichment rules for AWS attributes

## v1.0.7

- fix application discovery for rolling node deployments
- refactor spring and datasource discovery

## v1.0.6

- fix application name discovery

## v1.0.5

- update dependencies

## v1.0.4

- migration to new unified steadybit actionIds and targetTypes

## v1.0.3

- update dependencies

## v1.0.2

 - fix rpm dependencies

## v1.0.1

 - add linux package build

## v1.0.0

 - Initial release
