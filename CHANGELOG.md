# Changelog
All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](http://keepachangelog.com/en/1.0.0/)
and this project adheres to [Semantic Versioning](http://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed
- Nothing should go in this section, please add to the latest unreleased version (and update the corresponding date), or add a new version.

## [0.27.1] - 2026-11-05

### Security
- Upgraded Go to 1.27.3.
- Upgraded `github.com/aws/aws-sdk-go-v2` to v1.47.0 to address Uncaught Exception vulnerabilities.
- Pinned `golang.org/x/net` to v0.58.0 via `replace` directive to resolve CVE-2026-39821 (Improper Authentication in `x/net/idna`) and CVE-2026-33814 (Infinite loop in `x/net/http2`); package is a transitive dep of `oapi-codegen/runtime v1.7.0`.
- Pinned `golang.org/x/crypto` to v0.56.0 via `replace` directive to resolve multiple `ssh` package vulnerabilities: CVE-2026-39827, CVE-2026-39831, CVE-2026-46597, CVE-2026-39835, CVE-2026-56855, CVE-2026-78662 (Missing Release of Resource / Allocation Without Limits), CVE-2026-46598 (`ssh/agent`), and CVE-2026-42508 (`ssh/knownhosts`); package is a transitive dep of `oapi-codegen/runtime v1.7.0`.
- Pinned `github.com/labstack/echo/v4` to v4.15.4 via `replace` directive to resolve CVE-2026-55677 (Directory Traversal in middleware/pathutil); package is a transitive dep of `oapi-codegen/runtime v1.7.0`.
- Pinned `github.com/klauspost/compress` to v1.19.2 via `replace` directive to resolve Integer Overflow in `compress/s2`; package is a transitive dep of `oapi-codegen/runtime v1.7.0`.
- Upgraded system packages in `bin/test-workflow/Dockerfile` to address vulnerabilities in `libxml2`, `libattr1`, `libacl1`, `libsqlite3-0`, `perl`/`libperl5.40`, `zlib1g`, `libcups2t64`, `libglib2.0-0t64`, and `openjdk-21-jdk-headless`.

### Added
- Opt-in atomic writes of the access token file: set `CONJUR_TOKEN_ATOMIC_WRITE=true`, or pass `file.WithAtomicWrite()` to `file.NewAccessToken` when using the Go packages. The file is then replaced with a temp file + rename in the same directory, so readers never see a partially written token. The default is unchanged: the file is rewritten in place. There is no fallback to an in-place write: if the atomic write is not possible (the token directory is not writable, or the token file is a single-file volume mount such as a Kubernetes `subPath`), the write fails with `CAKC084` and is retried. Replacing a token file owned by another user is allowed and logged as a warning (`CAKC085`). Atomic writes replace the file: new files respect the umask, the mode of an existing file is not preserved, the new file is owned by the user running the client, hard links, ACLs and extended attributes are not preserved, and a symlink to the token file is followed and left in place. Readers must open the token file by path or mount its directory: a reader that holds the file open, or mounts only that file (e.g. a `subPath`), keeps seeing the old file after a rewrite. CNJR-15661
- `GetTokenAtomicWrite() bool` was added to the `config.Configuration` interface; code outside this repository that implements the interface must add it.

### Changed
- Upgraded Go runtime from 1.26 to 1.27.1 across all Dockerfiles and `go.mod`; Alpine base updated from 3.22 to 3.24, Debian dev image updated from Bullseye to Bookworm.
- Bumped helm chart versions
- Added a mechanism to ensure files/ dir exists in cluster-prep step. CNJR-15544

## [0.27.0] - 2026-06-01

### Changed
- Wrap Jenkins Docker build and internal-registry push steps in `retry(3)` to tolerate transient upstream registry failures.

### Security
- Bumped `golang.org/x/net` to v0.55.0 when building yq from source in test images to resolve CVE-2026-39821.
- Upgraded `libgnutls30t64` / `libgnutls30` in Debian-based images to address CVE-2026-42010.

### Fixed
- E2E workflow platform image build on current `google/cloud-sdk` (Debian Trixie): drop unavailable `software-properties-common` and use `VERSION_CODENAME` for the Docker apt repo.
- Align JWT invalid-SSL unit test expectation with enterprise `conjur-api-go` v0.14.1 error text.

## [0.26.13] - 2026-03-23

### Added
- Increase default HTTP timeout for the authn-jwt and authn-k8s paths to 60 seconds to match the 
  previously used default timeout value from conjur-api-go. (CNJR-13222)

### Security
- Upgrade otel module to 1.43 to resolve CVE-2026-29181. CNJR-13664

## [0.26.12] - 2026-03-18

### Added
- Update Cluster Prep Helm chart to support authn-gcp (CNJR-11714)
- Add support for configuring the Conjur HTTP timeout via the CONJUR_HTTP_TIMEOUT
  environment variable. (CNJR-12865)

### Changed
- Update the description of CONJUR_SSL_CERTIFICATE to make it less confusing (CNJR-4073)
- Upgrade to Go 1.26 (CNJR-13137)

### Fixed
- Fix yaml in mock values ([cyberark/conjur-authn-k8s-client#530](https://github.com/cyberark/conjur-authn-k8s-client/pull/530))

## [0.26.11] - 2025-12-30

### Changed
- Refactor logging level configuration to use a dedicated function in the configuration factory
- Update dependencies

## [0.26.10] - 2025-11-24

### Fixed
- Fix bug where "/api" was stripped from Conjur Edge URLs (CNJR-11919)

## [0.26.9] - 2025-11-19

### Changed
- Upgrade to Go 1.25 (CONJSE-2067)
- Update conjur-api-go to v0.13.9 (CNJR-11785)

## [0.26.8] - 2025-09-18

### Changed
- Updated documentation to align with Conjur Enterprise name change to Secrets Manager. (CNJR-10981)
- Clean up client cert file contents when a CAKC017 validation error occurs (CNJR-10032)
- Refactored JWT authentication logic to use the official `conjur-api-go` SDK method (`JWTAuthenticate`) instead of custom HTTP requests. (CNJR-10028)

## [0.26.7] - 2025-04-02

### Added
- Add support for Go HTTP proxy - see
  [Go docs](https://pkg.go.dev/golang.org/x/net/http/httpproxy#FromEnvironment) for usage
  (CNJR-3068, [cyberark/conjur-authn-k8s-client#528](https://github.com/cyberark/conjur-authn-k8s-client/pull/528))

## [0.26.6] - 2025-03-12

### Security
- Upgrade Go to 1.24 and unpin yq and build from master to resolve CVE-2025-22870. (CONJSE-1957)
- Deprecate the `cyberark/conjur-kubernetes-authenticator` Docker image. Use the `cyberark/conjur-authn-k8s-client` image instead.
  (CNJR-9101, [cyberark/conjur-authn-k8s-client#148](https://github.com/cyberark/conjur-authn-k8s-client/issues/148))

## [0.26.5] - 2024-12-20

### Security
- Bump golang.org/x/net to v0.33.0 to address CVE-2024-45338

## [0.26.4] - 2024-12-17

### Security
- Pin yq to an unreleased version that resolves CVE-2024-34156. (CONJSE-1905)

## [0.26.3] - 2024-07-26

### Changed
- Upgrade Go version (CNJR-4651)
- Update version number

## [0.26.2] - 2024-04-10

### Changed
- Upgrade Go to 1.22 (CONJSE-1842)

## [0.26.1] - 2023-12-28

### Security
- Increase length of signing key used for mTLS authentication to 4096 bits.
  (CONJSE-1819)

## [0.26.0] - 2023-07-18

### Security
- Update YAML files to include extra security layers to reduce Snyk vulnerabilities
  [cyberark/conjur-authn-k8s-client#523](https://github.com/cyberark/conjur-authn-k8s-client/pull/523)

### Added
- Log level is now configurable using the `LOG_LEVEL` environment variable or `conjur.org/log-level` annotation.
  The existing `DEBUG` environment variable and `conjur.org/debug-logging` annotation is deprecated and will be removed in a future update.
  [cyberark/conjur-authn-k8s-client#522](https://github.com/cyberark/conjur-authn-k8s-client/pull/522)

### Fixed
- Update RH base image to `ubi9/ubi` to match the libc version of the authenticator-client-builder image.
  [cyberark/conjur-authn-k8s-client#520](https://github.com/cyberark/conjur-authn-k8s-client/pull/520)

## [0.25.1] - 2023-06-12
### Security
- Upgrade Dockerfile base images to golang:1.20 and golang.org/x/sys dependency to 0.8.0
  [cyberark/conjur-authn-k8s-client#516](https://github.com/cyberark/conjur-authn-k8s-client/pull/516)
- Update ruby fom 2.5 to 3.1 in bin/parse-changelog.sh
  [cyberark/conjur-authn-k8s-client#514](https://github.com/cyberark/conjur-authn-k8s-client/pull/514)
- Upgrade container security settings
  [cyberark/conjur-authn-k8s-client#518](https://github.com/cyberark/conjur-authn-k8s-client/pull/518)

## [0.25.0] - 2023-03-17

### Removed
- Removed support for Conjur v4 and the `CONJUR_VERSION` env variable
  [cyberark/conjur-authn-k8s-client#505](https://github.com/cyberark/conjur-authn-k8s-client/pull/505)

### Changed
- Upgrade ruby from 2.4 to 3.1 in bin/test-workflow/test_app_summon/Dockerfile
  [cyberark/conjur-authn-k8s-client#508](https://github.com/cyberark/conjur-authn-k8s-client/pull/508)
- Upgrade base image in Dockerfiles to 1.19 and necessary dependencies
  [cyberark/conjur-authn-k8s-client#502](https://github.com/cyberark/conjur-authn-k8s-client/pull/502)
- Add a wait for the master before provisioning the follower in the CI tests.
  [cyberark/conjur-authn-k8s-client#499](https://github.com/cyberark/conjur-authn-k8s-client/pull/499)
- The version from the automated release should be used in the start up logs
  [cyberark/conjur-authn-k8s-client#503](https://github.com/cyberark/conjur-authn-k8s-client/pull/503)
- Update the docs for service account secret
  [cyberark/conjur-authn-k8s-client#509](https://github.com/cyberark/conjur-authn-k8s-client/pull/509)

## [0.24.0] - 2022-11-23
### Changed
- Add service account secret to Conjur Config Cluster Prep chart
  [cyberark/conjur-authn-k8s-client#486](https://github.com/cyberark/conjur-authn-k8s-client/pull/486)

## [0.23.8] - 2022-08-31
### Changed
- Update Cluster Prep Helm chart to support namespace label-based authentication.
  [cyberark/conjur-authn-k8s-client#482](https://github.com/cyberark/conjur-authn-k8s-client/pull/482)

## [0.23.7] - 2022-07-12
### Changed
- Updated dev/Dockerfile.debug and removed bin/test-workflow/test-app-summon/Dockerfile.builder
  and bin/test-workflow/test-app-summon/Dockerfile.oc
  [cyberark/conjur-authn-k8s-client#480](https://github.com/cyberark/conjur-authn-k8s-client/pull/480)

## [0.23.6] - 2022-06-16
### Security
- Added replace statement for gopkg.in/yaml.v3 prior to v3.0.1
  [cyberark/conjur-authn-k8s-client#475](https://github.com/cyberark/conjur-authn-k8s-client/pull/475)

## [0.23.5] - 2022-06-14
### Changed
- Update github.com/stretchr/testify to v1.7.2 and go.opentelemetry.io/otel to v1.7.0
  [cyberark/conjur-authn-k8s-client#472](https://github.com/cyberark/conjur-authn-k8s-client/pull/472)

### Security
- Update the Red Hat ubi image in Dockerfile
  [cyberark/conjur-authn-k8s-client#471](https://github.com/cyberark/conjur-authn-k8s-client/pull/471)

## [0.23.3] - 2022-05-19
### Security
- Update base image in bin/test-workflow/test_app_summon/Dockerfile.builder to Ruby 3
  [cyberark/conjur-authn-k8s-client#464](https://github.com/cyberark/conjur-authn-k8s-client/pull/464)

## [0.23.2] - 2022-03-23
### Changed
- Update to automated release process.[cyberark/conjur-authn-k8s-client#457](https://github.com/cyberark/conjur-authn-k8s-client/pull/457)

## [0.23.1] - 2022-02-11
### Added
- Authenticator client logs request IP address after login error.
  [cyberark/conjur-authn-k8s-client#439](https://github.com/cyberark/conjur-authn-k8s-client/pull/439)

### Changed
- If Cluster Prep Helm chart value `authnK8s.clusterRole.create` or
  `authnK8s.serviceAccount.create` is `false`, their corresponding `name` is no
  longer required, as these objects are not required for Authn-JWT.
  [cyberark/conjur-authn-k8s-client#445](https://github.com/cyberark/conjur-authn-k8s-client/pull/445)
  [cyberark/conjur-authn-k8s-client#452](https://github.com/cyberark/conjur-authn-k8s-client/pull/452)

### Fixed
- Fixes bug in Namespace Prep Helm chart's `conjur_connect_configmap.yaml`,
  which silently accepted missing values from the referenced Golden ConfigMap.
  [cyberark/conjur-authn-k8s-client#447](https://github.com/cyberark/conjur-authn-k8s-client/pull/447)

## [0.23.0] - 2022-01-14
### Added
- Add support for tracing with OpenTelemetry. This adds a new function to the authenticator, `AuthenticateWithContext`. The existing funtion, `Authenticate()` is deprecated and will be removed in a future upddate. [cyberark/conjur-authn-k8s-client#423](https://github.com/cyberark/conjur-authn-k8s-client/pull/423)
- Add support for Authn-JWT flow. [cyberark/conjur-authn-k8s-client#426](https://github.com/cyberark/conjur-authn-k8s-client/pull/426)
- Add support for configuration via Pod Annotations. [[cyberark/conjur-authn-k8s-client#407](https://github.com/cyberark/conjur-authn-k8s-client/pull/407)

### Changed
- The project Golang version is updated from the end-of-life v1.15 to version v1.17.
  [cyberark/conjur-authn-k8s-client#416](https://github.com/cyberark/conjur-authn-k8s-client/pull/416)
  [cyberark/conjur-authn-k8s-client#424](https://github.com/cyberark/conjur-authn-k8s-client/pull/424)
- Reduced default timeout for `waitForFile` from 1s to 50ms. [cyberark/conjur-authn-k8s-client#423](https://github.com/cyberark/conjur-authn-k8s-client/pull/423)
- Instead of getting K8s config object now you get Config Interface using NewConfigFromEnv() and ConfigFromEnv().
  This is a breaking change for software that leverages the `github.com/cyberark/conjur-authn-k8s-client/pkg/authenticator`
  Go package (e.g. Secretless and Secrets Provider for Kubernetes).
  [cyberark/conjur-authn-k8s-client#425](https://github.com/cyberark/conjur-authn-k8s-client/pull/425)
- Instead of getting K8s authenticator object now you get Authenticator Interface using NewAuthenticator() and NewAuthenticatorWithAccessToken(). [cyberark/conjur-authn-k8s-client#425](https://github.com/cyberark/conjur-authn-k8s-client/pull/425)

### Fixed
- Allows the Conjur certificate path in the conjur-config-cluster-prep Helm chart to be set to
  any user specified directory. [cyberark/conjur-authn-k8s-client#434](https://github.com/cyberark/conjur-authn-k8s-client/pull/434)

## [0.22.0] - 2021-09-17
### Added
- Introduces the `conjur-config-cluster-prep.yaml` and `conjur-config-namespace-prep.yaml` raw Kubernetes manifests generated from their corresponding Helm charts. These manifests provide an alternative method of configuring a Kubernetes cluster for the deployment of Conjur-authenticated applications for users unable to use  Helm in their environment.
  [cyberark/conjur-authn-k8s-client#338](https://github.com/cyberark/conjur-authn-k8s-client/issues/338)
- Added user-configurable Helm values for the names of resources created by the `conjur-config-namespace-prep` Helm chart
  [cyberark/conjur-authn-k8s-client#383](https://github.com/cyberark/conjur-authn-k8s-client/issues/383)

### Security
- Upgrades Openssl in Alpine to resolve CVE-2021-3711.
  [cyberark/conjur-authn-k8s-client#392](https://github.com/cyberark/conjur-authn-k8s-client/issues/392)
- Upgrades Alpine to v3.14 to resolve CVE-2021-36159.
  [cyberark/conjur-authn-k8s-client#374](https://github.com/cyberark/conjur-authn-k8s-client/issues/374)

## [0.21.0] - 2021-06-25
### Added
- Introduces the `conjur-config-cluster-prep` and `conjur-config-namespace-prep` Helm charts.
  Together these charts simplify the deployment of Conjur-authenticated applications as part of
  the [Simplified Client Configuration](https://github.com/cyberark/conjur-authn-k8s-client/blob/master/design/simple-client-configuration.md) feature.
  [cyberark/conjur-authn-k8s-client#232](https://github.com/cyberark/conjur-authn-k8s-client/issues/232)
  [cyberark/conjur-authn-k8s-client#249](https://github.com/cyberark/conjur-authn-k8s-client/issues/249)

## [0.20.0] - 2021-06-16
### Fixed
- Fixes bug in error handling within the `VerifyFileExists` method that resulted in a
  panic when the error from `os.Stat` was not `ErrNotExist`. The fix includes introducing
  the `CAKC058` error and log message for a file permissions error and the`CAKC059` error
  and log message for when the path to a file exists but is not a regular file.
  [cyberark/conjur-authn-k8s-client#252](https://github.com/cyberark/conjur-authn-k8s-client/issues/252)

### Changed
- The `CAKC048` log message now shows the release version for release builds
  and no longer includes the git commit hash in the log output.
  [cyberark/conjur-authn-k8s-client#196](https://github.com/cyberark/conjur-authn-k8s-client/issues/196)
- RH base image is now `ubi8/ubi` instead of `rhel7/rhel`.
  [cyberark/conjur-authn-k8s-client#324](https://github.com/cyberark/conjur-authn-k8s-client/pull/324)

## [0.19.1] - 2021-02-08
### Changed
- The `Authenticate` method now parses the authentication response and writes it
  to the token file, without the need to call `ParseAuthenticationResponse`.
  This is a breaking change for software that leverages the
  `github.com/cyberark/conjur-authn-k8s-client/pkg/authenticator`
  Go package (e.g. Secretless and Secrets Provider for Kubernetes); users of the
  Authn-K8s client Docker image are not impacted by this change.
  [cyberark/conjur-authn-k8s-client#180](https://github.com/cyberark/conjur-authn-k8s-client/issues/180)
- The project Golang version is updated from the end-of-life v1.12 to the latest
  version v1.15.
  [cyberark/conjur-authn-k8s-client#206](https://github.com/cyberark/conjur-authn-k8s-client/issues/206)
- The error message raised when the username doesn't include the `host/` prefix
  now suggests that the user check this. Previously the error message did not
  include any information about what was wrong with the username.
  [PR cyberark/conjur-authn-k8s-client#212](https://github.com/cyberark/conjur-authn-k8s-client/pull/212)

### Added
- Support for OpenShift 4.6 was certified as of this release.
- Support for OpenShift 4.7 was certified as of this release.

## [0.19.0] - 2020-10-08
### Added
- Users can set the `DEBUG` environment variable to run the client in debug mode and view more log messages.
  [cyberark/conjur-authn-k8s-client#134](https://github.com/cyberark/conjur-authn-k8s-client/issues/134)
- Errors in the certificate injection process on login are now printed to the client logs.
  [cyberark/conjur-authn-k8s-client#/170](https://github.com/cyberark/conjur-authn-k8s-client/issues/170)

### Changed
- Detailed logs moved from Info to Debug log level to decrease verbosity of log messages.
  [cyberark/conjur-authn-k8s-client#134](https://github.com/cyberark/conjur-authn-k8s-client/issues/134)
- Log level suffix was removed from log identifiers (e.g. `CAKC001**E**` -> `CAKC001`). To
  avoid conflicts, some log identifiers had to be changed. See [log_messages.go](https://github.com/cyberark/conjur-authn-k8s-client/blob/master/pkg/log/log_messages.go)
  for updated log identifiers.
  [cyberark/conjur-authn-k8s-client#134](https://github.com/cyberark/conjur-authn-k8s-client/issues/134)
- Log messages now show microseconds, for clarity and easier troubleshooting.
  [cyberark/conjur-authn-k8s-client#164](https://github.com/cyberark/conjur-authn-k8s-client/issues/164)

## [0.18.1] - 2020-09-13
### Fixed
- Logs now correctly print only the Conjur identity without the policy branch prefix.
  [cyberark/conjur-authn-k8s-client#126](https://github.com/cyberark/conjur-authn-k8s-client/issues/126)
- When authentication fails, the exponential backoff retry is correctly reset so
  that it will continue to attempt to authenticate until backoff is exhausted.
  [cyberark/conjur-authn-k8s-client#158](https://github.com/cyberark/conjur-authn-k8s-client/issues/158)

### Changed
- Wait slightly for the client certificate file to exist after login before
  raising an error.
  [cyberark/conjur-authn-k8s-client#119](https://github.com/cyberark/conjur-authn-k8s-client/issues/119)

## [0.18.0] - 2020-04-21
### Added
- Design for making project FIPS compliant to support users that require it -
  [design](design/fips-compliance.md), [cyberark/conjur-authn-k8s-client#106](https://github.com/cyberark/conjur-authn-k8s-client/issues/106)

### Changed
- The project now uses `goboring/golang` as its base image to be FIPS compliant
  [cyberark/conjur-authn-k8s-client#113](https://github.com/cyberark/conjur-authn-k8s-client/issues/113)
- The authenticator-client now runs as a limited user in the Docker image
  instead of as root, which is best practice and better follows the principle of
  least privilege
  [cyberark/conjur-authn-k8s-client#111](https://github.com/cyberark/conjur-authn-k8s-client/pull/111)

## [0.17.0] - 2020-04-07
### Added
- Authenticator client prints its version upon startup (#93)

## [0.16.1] - 2020-02-18
### Fixed
- Only publish to DockerHub / RH registry when there is a new version
  (#72, #74, #79, #83)

### Changed
- Clean up implementation of default CONJUR_VERSION and add unit tests (#80)

### Added
- Added pipeline step to validate CHANGELOG format and update CHANGELOG to meet
  keepachangelog standard (#82)

## [0.16.0] - 2020-01-21
### Changed
- Enable authenticating hosts that have their application identity defined in
  annotations instead of in the id. Hosts that have their application identity
  in the id can be authenticated as well.

## [0.15.0] - 2019-11-26
### Changed
- Enable authenticating hosts that are defined anywhere in the policy tree, instead
  of only hosts that are defined under `conjur/authn-k8s/<service-id>/apps`.

## [0.14.0] - 2019-09-04
### Added
- Added a `log` package with a centralized file for log messages
- Added a constructor for `Authenticator` that receives an AccessToken

### Changed
- Moved all AccessToken related work to a separate package
- Moved all log related work to the `log` package
- NewFromEnv **signature has changed** - method does not take input parameters
  anymore and is using default values for `tokenFilePath` & `clientCertPath`.
  These parameters can also be set as environment variables:
    - `tokenFilePath` can be set with `CONJUR_AUTHN_TOKEN_FILE`
    - `clientCertPath` can be set with `CONJUR_CLIENT_CERT_PATH`

## [0.13.0] - 2019-03-08
### Fixed
- Fixed issues with certificate expiration not being handled properly

### Added
- Added ability to specify token timeout with `CONJUR_TOKEN_TIMEOUT` variable

### Changed
- Modules have been reorganized to DRY out the main runner module

## [0.12.0] - 0000-00-00
### Changed
- Reorganized file structure of project to make importable

## [0.11.1] - 0000-00-00
### Fixed
- Fixed bug with request body during v4 authentication.

## [0.11.0] - 0000-00-00
### Added
- Added support for Conjur v5.
- Added `CONJUR_VERSION` env variable ('4' or '5', defaults to '5').

## [0.10.2] - 0000-00-00
### Added
- Added a RedHat-certified version of the image.

## [0.10.1] - 0000-00-00
### Fixed
- Fix an issue where sidecar fails when not run as root user.

[Unreleased]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.26.12...HEAD
[0.26.12]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.26.11...v0.26.12
[0.26.11]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.26.10...v0.26.11
[0.26.10]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.26.9...v0.26.10
[0.26.9]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.26.8...v0.26.9
[0.26.8]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.26.7...v0.26.8
[0.26.7]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.26.6...v0.26.7
[0.26.6]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.26.5...v0.26.6
[0.26.5]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.26.4...v0.26.5
[0.26.4]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.26.3...v0.26.4
[0.26.3]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.26.2...v0.26.3
[0.26.2]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.26.1...v0.26.2
[0.26.1]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.26.0...v0.26.1
[0.26.0]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.25.1...v0.26.0
[0.25.1]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.25.0...v0.25.1
[0.25.0]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.24.0...v0.25.0
[0.24.0]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.23.8...v0.24.0
[0.23.8]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.23.7...v0.23.8
[0.23.7]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.23.6...v0.23.7
[0.23.6]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.23.5...v0.23.6
[0.23.5]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.23.3...v0.23.5
[0.23.3]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.23.2...v0.23.3
[0.23.2]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.23.1...v0.23.2
[0.23.1]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.23.0...v0.23.1
[0.23.0]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.22.0...v0.23.0
[0.22.0]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.21.0...v0.22.0
[0.21.0]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.20.0...v0.21.0
[0.20.0]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.19.1...v0.20.0
[0.19.1]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.19.0...v0.19.1
[0.19.0]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.18.1...v0.19.0
[0.18.1]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.18.0...v0.18.1
[0.18.0]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.17.0...v0.18.0
[0.17.0]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.16.1...v0.17.0
[0.16.1]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.16.0...v0.16.1
[0.16.0]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.15.0...v0.16.0
[0.15.0]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.14.0...v0.15.0
[0.14.0]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.13.0...v0.14.0
[0.13.0]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.12.0...v0.13.0
[0.12.0]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.11.1...v0.12.0
[0.11.1]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.11.0...v0.11.1
[0.11.0]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.10.2...v0.11.0
[0.10.2]: https://github.com/cyberark/conjur-authn-k8s-client/compare/v0.10.1...v0.10.2
[0.10.1]: https://github.com/cyberark/conjur-authn-k8s-client/releases/tag/v0.10.1
