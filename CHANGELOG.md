# Changelog

## 1.24.0 (2026-12-07)

## What's Changed
* fix: pin actions to SHA by @cb80 in https://github.com/openkcm/common-sdk/pull/366
* fix: bump otel semantic conventions by @cb80 in https://github.com/openkcm/common-sdk/pull/368
* feat: data events by @alienvspredator in https://github.com/openkcm/common-sdk/pull/367


**Full Changelog**: https://github.com/openkcm/common-sdk/compare/v1.23.1...v1.24.0

## 1.23.1 (2026-12-01)

## What's Changed
* fix: add fips140 version information to status server response by @nnicora in https://github.com/openkcm/common-sdk/pull/354
* fix(fingerprint): remove sensitive header values from debug log by @pabloszel11 in https://github.com/openkcm/common-sdk/pull/360
* chore: add CODEOWNERS file by @cb80 in https://github.com/openkcm/common-sdk/pull/363
* fix: expose and push metrics to OTLP collector with Prometheus and OTLP protocols by @nnicora in https://github.com/openkcm/common-sdk/pull/358
* fix: improve the tests coverage of commonfs and commongpc and add new package commontls by @nnicora in https://github.com/openkcm/common-sdk/pull/343
* fix(deps): bump the gomod-group group with 2 updates by @dependabot[bot] in https://github.com/openkcm/common-sdk/pull/364


**Full Changelog**: https://github.com/openkcm/common-sdk/compare/v1.23.0...v1.23.1

## 1.23.0 (2026-11-25)

## What's Changed
* fix(deps): bump the gomod-group group with 2 updates by @dependabot[bot] in https://github.com/openkcm/common-sdk/pull/353
* fix(deps): bump actions/create-github-app-token from 3.3.0 to 3.4.0 in the actions-group group by @dependabot[bot] in https://github.com/openkcm/common-sdk/pull/356
* fix(deps): bump the gomod-group group with 2 updates by @dependabot[bot] in https://github.com/openkcm/common-sdk/pull/357
* feat(audit): add dpp events by @pabloszel11 in https://github.com/openkcm/common-sdk/pull/359
* feat(telemetry): propagate W3C context and correlate logs by @alienvspredator in https://github.com/openkcm/common-sdk/pull/355


**Full Changelog**: https://github.com/openkcm/common-sdk/compare/v1.22.0...v1.23.0

## 1.22.0 (2026-11-16)

## What's Changed
* fix(deps): bump the gomod-group group with 3 updates by @dependabot[bot] in https://github.com/openkcm/common-sdk/pull/351
* feat: add retry and metrics to http client by @jmpTeixeira02 in https://github.com/openkcm/common-sdk/pull/350
* feat: retry mechanism on grpc methods by @jmpTeixeira02 in https://github.com/openkcm/common-sdk/pull/349


**Full Changelog**: https://github.com/openkcm/common-sdk/compare/v1.21.1...v1.22.0

## [1.21.1](https://github.com/openkcm/common-sdk/compare/v1.21.0...v1.21.1) (2026-11-03)


### Bug Fixes

* **deps:** bump github.com/thomaspoignant/go-feature-flag from 1.57.0 to 1.57.1 in the gomod-group group ([#344](https://github.com/openkcm/common-sdk/issues/344)) ([fbd6128](https://github.com/openkcm/common-sdk/commit/fbd6128e7551e98375e5531697abf72e1e4ddcba))
* **deps:** bump the gomod-group group with 5 updates ([#347](https://github.com/openkcm/common-sdk/issues/347)) ([24bf392](https://github.com/openkcm/common-sdk/commit/24bf39226f36c9e92e2e1171307c3185a76db4e9))
* **logger:** correct default field name for log level attribute ([#346](https://github.com/openkcm/common-sdk/issues/346)) ([426e3e3](https://github.com/openkcm/common-sdk/commit/426e3e33e3e3ae0072bd75633aa46dc888815f63))

## [1.21.0](https://github.com/openkcm/common-sdk/compare/v1.20.0...v1.21.0) (2026-10-23)


### Features

* queued audit logger ([#341](https://github.com/openkcm/common-sdk/issues/341)) ([ba47bed](https://github.com/openkcm/common-sdk/commit/ba47bedde91624d2cdcd56d387155db921b22536))
* **status:** expose build info and FIPS-140 evidence via prometheus ([#340](https://github.com/openkcm/common-sdk/issues/340)) ([202b2fa](https://github.com/openkcm/common-sdk/commit/202b2fa0b7fe308bfafec5b12a2d23ab2678c6c6))


### Bug Fixes

* **deps:** bump the gomod-group group across 1 directory with 21 updates ([#339](https://github.com/openkcm/common-sdk/issues/339)) ([a3f16f3](https://github.com/openkcm/common-sdk/commit/a3f16f321e07a6f369ef6d142aa231cf65ae8678))
* update README.md content to include project details and security policy link. ([cf18e80](https://github.com/openkcm/common-sdk/commit/cf18e80b3f933cbb149036c510a16d691cd9f30f))

## [1.20.0](https://github.com/openkcm/common-sdk/compare/v1.19.4...v1.20.0) (2026-10-02)


### Features

* **audit:** add accessGranted event ([#335](https://github.com/openkcm/common-sdk/issues/335)) ([bee3fb8](https://github.com/openkcm/common-sdk/commit/bee3fb8674b112767bb280a01b662e429dc0c6f8))


### Bug Fixes

* **deps:** bump github.com/open-feature/go-sdk from 1.18.0 to 1.19.0 in the gomod-group group ([#334](https://github.com/openkcm/common-sdk/issues/334)) ([4b625fa](https://github.com/openkcm/common-sdk/commit/4b625fa23b080d116bf30d4d6954328a6e2ff7e6))

## [1.19.4](https://github.com/openkcm/common-sdk/compare/v1.19.3...v1.19.4) (2026-09-23)


### Bug Fixes

* allow tls renegotiation ([#331](https://github.com/openkcm/common-sdk/issues/331)) ([e28c626](https://github.com/openkcm/common-sdk/commit/e28c6267ba01da5288246590cb1a66e2961ae3ad))
* **deps:** bump the gomod-group group with 4 updates ([#330](https://github.com/openkcm/common-sdk/issues/330)) ([8f5d298](https://github.com/openkcm/common-sdk/commit/8f5d2980a027a879300670d1639aa4ca23e08493))

## [1.19.3](https://github.com/openkcm/common-sdk/compare/v1.19.2...v1.19.3) (2026-09-18)


### Bug Fixes

* **deps:** bump the gomod-group group across 1 directory with 5 updates ([#327](https://github.com/openkcm/common-sdk/issues/327)) ([4655525](https://github.com/openkcm/common-sdk/commit/4655525a99a2b4261c9521f203eaf88dad289c45))

## [1.19.2](https://github.com/openkcm/common-sdk/compare/v1.19.1...v1.19.2) (2026-09-07)


### Bug Fixes

* **deps:** bump go.opentelemetry.io/collector/pdata from 1.62.0 to 1.63.0 in the gomod-group group across 1 directory ([#314](https://github.com/openkcm/common-sdk/issues/314)) ([ed18bcd](https://github.com/openkcm/common-sdk/commit/ed18bcd9d836481e413f1f06a7ee9adb1311e81b))
* **deps:** bump the gomod-group group across 1 directory with 4 updates ([#319](https://github.com/openkcm/common-sdk/issues/319)) ([19fc0e5](https://github.com/openkcm/common-sdk/commit/19fc0e525485fd6259cf440c5436b68cff61c5e5))
* **deps:** bump the gomod-group group across 1 directory with 4 updates ([#320](https://github.com/openkcm/common-sdk/issues/320)) ([d3edca4](https://github.com/openkcm/common-sdk/commit/d3edca4eb8ef22adc6ae6def06ce0acb570b5e42))
* **deps:** bump the gomod-group group with 18 updates ([#322](https://github.com/openkcm/common-sdk/issues/322)) ([2e4b52f](https://github.com/openkcm/common-sdk/commit/2e4b52f0671d73de74ee71c180ba07c684fd0731))
* disable exhaustruct_v5 linter ([#321](https://github.com/openkcm/common-sdk/issues/321)) ([fd15484](https://github.com/openkcm/common-sdk/commit/fd154844402521b9d6a2e68c3b8c1a27d49b2dcf))

## [1.19.1](https://github.com/openkcm/common-sdk/compare/v1.19.0...v1.19.1) (2026-08-06)


### Bug Fixes

* bump otel to v1.45.0 and align semconv to resolve schema URL con… ([#315](https://github.com/openkcm/common-sdk/issues/315)) ([27aa67f](https://github.com/openkcm/common-sdk/commit/27aa67fa80241c0e5d293dfffba3b0fc36a721d6))

## [1.19.0](https://github.com/openkcm/common-sdk/compare/v1.18.0...v1.19.0) (2026-08-05)


### Features

* Add wrapper repo fields to BuildInfo ([#311](https://github.com/openkcm/common-sdk/issues/311)) ([a3e2f93](https://github.com/openkcm/common-sdk/commit/a3e2f93)) - Adds wrapperSha, wrapperRepo, and wrapperOrg fields to the Component struct to support tracking wrapper repository information


### Bug Fixes

* **deps:** bump the gomod-group group across 1 directory with 6 updates ([#307](https://github.com/openkcm/common-sdk/issues/307)) ([726eabc](https://github.com/openkcm/common-sdk/commit/726eabc840e1c85c32c99d4b125b53d11fa79bb6))
* **deps:** bump the gomod-group group with 2 updates ([#308](https://github.com/openkcm/common-sdk/issues/308)) ([0a878bb](https://github.com/openkcm/common-sdk/commit/0a878bbd35dbaf8a869392d5872d7d73f94b233e))

## [1.18.0](https://github.com/openkcm/common-sdk/compare/v1.17.0...v1.18.0) (2026-06-25)


### Features

* introduce feature flags ([#301](https://github.com/openkcm/common-sdk/issues/301)) ([ec69c38](https://github.com/openkcm/common-sdk/commit/ec69c3828185fbd87e30d148ac1648a5b209f9c7))


### Bug Fixes

* change SecurityHeadersMiddleware to constructor pattern ([#303](https://github.com/openkcm/common-sdk/issues/303)) ([a9d985d](https://github.com/openkcm/common-sdk/commit/a9d985dfad282e064cfffb011a10e615ff7e2ee6))

## [1.17.0](https://github.com/openkcm/common-sdk/compare/v1.16.1...v1.17.0) (2026-06-16)


### Features

* configurable client data ttl ([#298](https://github.com/openkcm/common-sdk/issues/298)) ([6c2c00e](https://github.com/openkcm/common-sdk/commit/6c2c00e512ab6dd766c9ff4804307b50e3a3d553))


### Bug Fixes

* **deps:** bump go.opentelemetry.io/collector/pdata from 1.59.0 to 1.60.0 in the gomod-group group ([#299](https://github.com/openkcm/common-sdk/issues/299)) ([3566959](https://github.com/openkcm/common-sdk/commit/35669598b74c9c75201b095e352d32d050d69523))

## [1.16.1](https://github.com/openkcm/common-sdk/compare/v1.16.0...v1.16.1) (2026-06-01)


### Bug Fixes

* add possibility to disable the viper decoder config ([#287](https://github.com/openkcm/common-sdk/issues/287)) ([d2e11bb](https://github.com/openkcm/common-sdk/commit/d2e11bba999d27f0a81a4e9b7b54043773c3abe9))
* bump otel semantic conventions ([#295](https://github.com/openkcm/common-sdk/issues/295)) ([b00fba9](https://github.com/openkcm/common-sdk/commit/b00fba9910d0563e074ee3d2393cbd1bd039c341))
* commonhttp client oath2 secrets injections ([#268](https://github.com/openkcm/common-sdk/issues/268)) ([0239c7b](https://github.com/openkcm/common-sdk/commit/0239c7bae42e09fdd424b87ccce6407c150de60a))
* **deps:** bump github.com/samber/oops from 1.21.0 to 1.22.0 in the gomod-group group across 1 directory ([#296](https://github.com/openkcm/common-sdk/issues/296)) ([6eee11a](https://github.com/openkcm/common-sdk/commit/6eee11af6bd066d2fc1b1db52223cec01d744ab7))
* **deps:** bump the gomod-group group with 2 updates ([#293](https://github.com/openkcm/common-sdk/issues/293)) ([b01bb12](https://github.com/openkcm/common-sdk/commit/b01bb12ba160a35df0c068e194696846182abfdb))
* include the version field into the GRPCClient config ([#270](https://github.com/openkcm/common-sdk/issues/270)) ([8bc245f](https://github.com/openkcm/common-sdk/commit/8bc245ff5bf3a9e4a999c2f48559763753a7968f))
* remove deprecated creation http client and usage of it ([#183](https://github.com/openkcm/common-sdk/issues/183)) ([d6b2253](https://github.com/openkcm/common-sdk/commit/d6b22536bfc928d6dcc2ecb0e9fa6120c7de86b5))

## [1.16.0](https://github.com/openkcm/common-sdk/compare/v1.15.2...v1.16.0) (2026-05-18)


### Features

* Add middleware for common security headers ([#290](https://github.com/openkcm/common-sdk/issues/290)) ([17dc792](https://github.com/openkcm/common-sdk/commit/17dc7923e6b4ed6fd44fff04efa4e383749abd02))


### Bug Fixes

* clientData hijack potential ([#288](https://github.com/openkcm/common-sdk/issues/288)) ([dab998a](https://github.com/openkcm/common-sdk/commit/dab998a84d4b5d4c3e64cc10514b8dd7a6076026))
* **deps:** bump go.opentelemetry.io/collector/pdata from 1.55.0 to 1.56.0 in the gomod-group group ([#286](https://github.com/openkcm/common-sdk/issues/286)) ([67dba59](https://github.com/openkcm/common-sdk/commit/67dba59abfe8158f6c3baf07e8d9f17f26c24ac7))
* **deps:** bump the gomod-group group with 3 updates ([#289](https://github.com/openkcm/common-sdk/issues/289)) ([cce654e](https://github.com/openkcm/common-sdk/commit/cce654e1b4b9584dfffd6ccf99ed850afffc149a))
* linter findings ([#291](https://github.com/openkcm/common-sdk/issues/291)) ([c236369](https://github.com/openkcm/common-sdk/commit/c236369218db85a3ad6b1be3c5a13c5cf69e3aee))

## [1.15.2](https://github.com/openkcm/common-sdk/compare/v1.15.1...v1.15.2) (2026-04-13)


### Bug Fixes

* **deps:** bump the gomod-group group across 1 directory with 20 updates ([#284](https://github.com/openkcm/common-sdk/issues/284)) ([8d67422](https://github.com/openkcm/common-sdk/commit/8d67422827c658a97947f54b6e3ca63d7b65acd3))

## [1.15.1](https://github.com/openkcm/common-sdk/compare/v1.15.0...v1.15.1) (2026-04-08)


### Bug Fixes

* send intropection params in the request body ([#274](https://github.com/openkcm/common-sdk/issues/274)) ([5568ad0](https://github.com/openkcm/common-sdk/commit/5568ad01fff0da87beb64ed024fb75591c184fd2))

## [1.15.0](https://github.com/openkcm/common-sdk/compare/v1.14.2...v1.15.0) (2026-04-07)


### Features

* add mapstructure tag to all values related to HTTP Client ([#277](https://github.com/openkcm/common-sdk/issues/277)) ([6110f65](https://github.com/openkcm/common-sdk/commit/6110f65366d52fda9018dd2e7c4f705e58949ff0))


### Bug Fixes

* use an actively maintained yaml package ([#273](https://github.com/openkcm/common-sdk/issues/273)) ([f943b18](https://github.com/openkcm/common-sdk/commit/f943b185829a9f420927969a267de2fc5ac7232f))

## [1.14.2](https://github.com/openkcm/common-sdk/compare/v1.14.1...v1.14.2) (2026-03-30)


### Bug Fixes

* **deps:** bump the gomod-group group across 1 directory with 4 updates ([#269](https://github.com/openkcm/common-sdk/issues/269)) ([4ee075f](https://github.com/openkcm/common-sdk/commit/4ee075f267e026e333a48e67c726c5a455154663))
* switch jsonpath modules ([#264](https://github.com/openkcm/common-sdk/issues/264)) ([6128f9f](https://github.com/openkcm/common-sdk/commit/6128f9f7a0ca21d9d394e124ca6e3a644091732e))
* use the public http client to fetch public keys ([#271](https://github.com/openkcm/common-sdk/issues/271)) ([a2b201c](https://github.com/openkcm/common-sdk/commit/a2b201cb50a6fb99a4f4e7b65995aeb378779c68))

## [1.14.1](https://github.com/openkcm/common-sdk/compare/v1.14.0...v1.14.1) (2026-03-23)


### Bug Fixes

* **deps:** bump google.golang.org/grpc from 1.79.2 to 1.79.3 ([#263](https://github.com/openkcm/common-sdk/issues/263)) ([14d4788](https://github.com/openkcm/common-sdk/commit/14d478834742cb4a7e87e9c579dbf6ff23cb2c65))
* Update dependabot config ([#262](https://github.com/openkcm/common-sdk/issues/262)) ([231c1f8](https://github.com/openkcm/common-sdk/commit/231c1f8d8bcbbb0f8d436fdc8a14114681aa41e7))

## [1.14.0](https://github.com/openkcm/common-sdk/compare/v1.13.0...v1.14.0) (2026-03-12)


### Features

* add OIDC package for ExtAuthZ and Session Manager ([#246](https://github.com/openkcm/common-sdk/issues/246)) ([517d12d](https://github.com/openkcm/common-sdk/commit/517d12d4d3c2d2fc4e92cb95fba4260439a1d18c))
* add possibility to skip token introspection ([#260](https://github.com/openkcm/common-sdk/issues/260)) ([786dca0](https://github.com/openkcm/common-sdk/commit/786dca0a59c50f745500fb0e99303e44fc0a761f))
* db telemetry ([#251](https://github.com/openkcm/common-sdk/issues/251)) ([aa7eda6](https://github.com/openkcm/common-sdk/commit/aa7eda665f635f78b2e9d3dea9ac11c27fb77020))


### Bug Fixes

* **deps:** bump the gomod-group group across 1 directory with 20 updates ([#258](https://github.com/openkcm/common-sdk/issues/258)) ([04584c7](https://github.com/openkcm/common-sdk/commit/04584c75968eb3db6bc5506ef65e055582f8e131))

## [1.13.0](https://github.com/openkcm/common-sdk/compare/v1.12.0...v1.13.0) (2026-02-23)


### Features

* **fingerprint:** export WithFingerprint function ([#252](https://github.com/openkcm/common-sdk/issues/252)) ([78926b9](https://github.com/openkcm/common-sdk/commit/78926b9d699b5326c281124fa496c8f11c52bbb3))


### Bug Fixes

* some refactoring not breaking the old behaviour ([#250](https://github.com/openkcm/common-sdk/issues/250)) ([cca11d4](https://github.com/openkcm/common-sdk/commit/cca11d4a9f51f19eb1d92918636b3af54644cc9d))

## [1.12.0](https://github.com/openkcm/common-sdk/compare/v1.11.0...v1.12.0) (2026-02-10)


### Features

* jwks add RFC 7638-compliant thumbprint and kid generation  ([41fcc28](https://github.com/openkcm/common-sdk/commit/41fcc2874b568e6fb4ef27f540377c0767ce6f47))


### Bug Fixes

* bump otel semconv dependency ([#247](https://github.com/openkcm/common-sdk/issues/247)) ([2d24745](https://github.com/openkcm/common-sdk/commit/2d24745f354938e7877da2685f3dc9d306a582af))


### Performance Improvements

* preallocate based on linter findings ([#237](https://github.com/openkcm/common-sdk/issues/237)) ([b8f21ad](https://github.com/openkcm/common-sdk/commit/b8f21ad2998d7faa380ed66c4c7d27a4b485a4cf))

## [1.11.0](https://github.com/openkcm/common-sdk/compare/v1.10.0...v1.11.0) (2026-01-23)


### Features

* jwks export client store and update API  ([9064874](https://github.com/openkcm/common-sdk/commit/90648740e7f11e158ddb637e9a22ab1e01321409))
* jwks improve cache concurrency and error handling  ([783c640](https://github.com/openkcm/common-sdk/commit/783c64032bf2b3f1b976b454b37937f171e59352))

## [1.10.0](https://github.com/openkcm/common-sdk/compare/v1.9.0...v1.10.0) (2026-01-13)


### Features

* add jwks client  ([6535720](https://github.com/openkcm/common-sdk/commit/65357206e1ab0cbe54aa3e53c7e56377928f0a7a))
* add jwks_provider ([#219](https://github.com/openkcm/common-sdk/issues/219)) ([8058e9f](https://github.com/openkcm/common-sdk/commit/8058e9f2aeac24fd92c872291a6d606f36a46b4f))
* add validator for x5c  ([00df734](https://github.com/openkcm/common-sdk/commit/00df734d55b245b74945865cc02ef2a12fef54c4))

## [1.9.0](https://github.com/openkcm/common-sdk/compare/v1.8.0...v1.9.0) (2025-12-19)


### Features

* add jwk builder and http endpoint  ([9bb33cd](https://github.com/openkcm/common-sdk/commit/9bb33cda48efaf4d1fc9ea96e601623e7eecb3d8))
* **audit:** enhance CMK events with systemID field ([#209](https://github.com/openkcm/common-sdk/issues/209)) ([a78e030](https://github.com/openkcm/common-sdk/commit/a78e030997970d52574076ca8e9ee1d901a94ce0))
* **audit:** extend unauthorized event ([#198](https://github.com/openkcm/common-sdk/issues/198)) ([ec356a1](https://github.com/openkcm/common-sdk/commit/ec356a1fe9717c9898ba17351381555c369874da))


### Bug Fixes

* adjust logs of the status server; add a new function helping to set up the base of server ([#184](https://github.com/openkcm/common-sdk/issues/184)) ([d8dde2e](https://github.com/openkcm/common-sdk/commit/d8dde2e14430bccc6c20be291a6f8134ec292993))
* **audit:** add resource and action to properties and refactor ([#199](https://github.com/openkcm/common-sdk/issues/199)) ([83ec4e1](https://github.com/openkcm/common-sdk/commit/83ec4e1f64249546c9369794eed0b5e9b25b4d63))
* **audit:** delete systemID from CMK fields ([#214](https://github.com/openkcm/common-sdk/issues/214)) ([11f5cea](https://github.com/openkcm/common-sdk/commit/11f5cea63dde6567993f5b58aad0116b91d03f68))

## [1.8.0](https://github.com/openkcm/common-sdk/compare/v1.7.0...v1.8.0) (2025-12-03)


### Features

* csrf ([#190](https://github.com/openkcm/common-sdk/issues/190)) ([9c4ba9c](https://github.com/openkcm/common-sdk/commit/9c4ba9c804476eb7378c2b6335983196b7a274d0))

## [1.7.0](https://github.com/openkcm/common-sdk/compare/v1.6.2...v1.7.0) (2025-12-02)


### Features

* add fingerprint package ([#185](https://github.com/openkcm/common-sdk/issues/185)) ([371564f](https://github.com/openkcm/common-sdk/commit/371564f7495f386a5b02e298dbb1eac07c6deb58))
* add jwtsigning package with signing and verification logic ([#168](https://github.com/openkcm/common-sdk/issues/168)) ([38e8ae1](https://github.com/openkcm/common-sdk/commit/38e8ae1ab1c3a7eec0df83096ac13bda99a58d35))
* new audit events for CMK detachment and CMK tenant deletion ([92980a0](https://github.com/openkcm/common-sdk/commit/92980a0f420e8162c216284d531cdda2a51dc291)), closes [#186](https://github.com/openkcm/common-sdk/issues/186)

## [1.6.2](https://github.com/openkcm/common-sdk/compare/v1.6.1...v1.6.2) (2025-11-26)


### Bug Fixes

* Fix BuildInfo yaml serialization ([#179](https://github.com/openkcm/common-sdk/issues/179)) ([d82c67b](https://github.com/openkcm/common-sdk/commit/d82c67b76cca1d57063e71265e096b584e35a8e7))
* introduce a new creation http client using the oauth2 ([#177](https://github.com/openkcm/common-sdk/issues/177)) ([cd5c71b](https://github.com/openkcm/common-sdk/commit/cd5c71bcfcde05a59b6480073a2d9a8e4c227fc1))
* refactor the mtls loading ([#180](https://github.com/openkcm/common-sdk/issues/180)) ([09223a3](https://github.com/openkcm/common-sdk/commit/09223a3469ff0240693b735bd690fd7ec347c99c))
* updated different codes to comply with lints ([#178](https://github.com/openkcm/common-sdk/issues/178)) ([2f10e70](https://github.com/openkcm/common-sdk/commit/2f10e70cd9a622a0c3e5e9fa6c06db8ae414554a))

## [1.6.1](https://github.com/openkcm/common-sdk/compare/v1.6.0...v1.6.1) (2025-11-24)


### Bug Fixes

* **deps:** bump github.com/samber/oops from 1.19.3 to 1.19.4 ([#166](https://github.com/openkcm/common-sdk/issues/166)) ([756023b](https://github.com/openkcm/common-sdk/commit/756023b4e8a38e08772ac82be38aaad0d3d06d40))
* **deps:** bump github.com/samber/slog-multi from 1.5.0 to 1.6.0 ([#167](https://github.com/openkcm/common-sdk/issues/167)) ([d1debc4](https://github.com/openkcm/common-sdk/commit/d1debc48a2865505c426cf2deebf97f90706e462))
* **deps:** bump go.opentelemetry.io/collector/pdata from 1.45.0 to 1.46.0 ([#165](https://github.com/openkcm/common-sdk/issues/165)) ([a2ca7fc](https://github.com/openkcm/common-sdk/commit/a2ca7fc550834897fd113138dc45de518aad14e2))
* **deps:** bump google.golang.org/grpc from 1.76.0 to 1.77.0 ([#170](https://github.com/openkcm/common-sdk/issues/170)) ([2ff7df3](https://github.com/openkcm/common-sdk/commit/2ff7df3db4bfdb582f589d2864b451568565fe55))
* include components to BuildInfo for version endpoint ([#173](https://github.com/openkcm/common-sdk/issues/173)) ([eed00e4](https://github.com/openkcm/common-sdk/commit/eed00e4ab32a2c20436f0ef0d5350f59a33285c7))
* inject as build information the decoded value if applicable ([#169](https://github.com/openkcm/common-sdk/issues/169)) ([f064951](https://github.com/openkcm/common-sdk/commit/f0649518655999bea38d5512b8e93237b166de98))
* retract v2 ([#175](https://github.com/openkcm/common-sdk/issues/175)) ([e11231d](https://github.com/openkcm/common-sdk/commit/e11231de094346fb18623422a9b7358b9b10949a))

## [1.6.0](https://github.com/openkcm/common-sdk/compare/v1.5.2...v1.6.0) (2025-11-10)


### ⚠ BREAKING CHANGES

* **auth:** redesign client data struct ([#158](https://github.com/openkcm/common-sdk/issues/158))


### Miscellaneous Chores

* reset version to 1.6.0 ([adab21a](https://github.com/openkcm/common-sdk/commit/adab21a72f74b2d56c549eb0d1714af843f234e9))

## [1.5.2](https://github.com/openkcm/common-sdk/compare/v1.5.1...v1.5.2) (2025-10-30)


### Bug Fixes

* race conditions ([#153](https://github.com/openkcm/common-sdk/issues/153)) ([2c08833](https://github.com/openkcm/common-sdk/commit/2c08833931e9f2383034b95e6b1dfe5c34f214b9))
* switch defaults library ([#154](https://github.com/openkcm/common-sdk/issues/154)) ([4b9dd38](https://github.com/openkcm/common-sdk/commit/4b9dd3856c715260189d511e8182c406fcd16913))

## [1.5.1](https://github.com/openkcm/common-sdk/compare/v1.5.0...v1.5.1) (2025-10-29)


### Bug Fixes

* add back the loading defaults from fields tags ([#151](https://github.com/openkcm/common-sdk/issues/151)) ([8065e68](https://github.com/openkcm/common-sdk/commit/8065e68632ad2e23bda0e579f13cbc83ca37040c))

## [1.5.0](https://github.com/openkcm/common-sdk/compare/v1.4.7...v1.5.0) (2025-10-28)


### Features

* add audit log events cmkAvailable and cmkUnavailable ([#147](https://github.com/openkcm/common-sdk/issues/147)) ([a56f745](https://github.com/openkcm/common-sdk/commit/a56f7452fcaf0737596c57f32bbf8e586081e975))
* general HTTP client support ([#148](https://github.com/openkcm/common-sdk/issues/148)) ([12349ad](https://github.com/openkcm/common-sdk/commit/12349ad087ba4661b4e401d87c99158bdb79ed38))


### Bug Fixes

* **deps:** bump go.opentelemetry.io/collector/pdata from 1.43.0 to 1.44.0 ([#146](https://github.com/openkcm/common-sdk/issues/146)) ([5fa3bc3](https://github.com/openkcm/common-sdk/commit/5fa3bc309d214828937e863e5facf5be26de7228))
* Remove telemetry url config for gRPC exporters ([#149](https://github.com/openkcm/common-sdk/issues/149)) ([9ff68dd](https://github.com/openkcm/common-sdk/commit/9ff68ddbd68500f84eea3daa5ff18ef1db6d35db))

## [1.4.7](https://github.com/openkcm/common-sdk/compare/v1.4.6...v1.4.7) (2025-10-10)


### Bug Fixes

* assigning nil to chan that is still in use ([#143](https://github.com/openkcm/common-sdk/issues/143)) ([1db0043](https://github.com/openkcm/common-sdk/commit/1db0043793cbf7cd48e64b626a01b457db1fb3fe))
* **deps:** bump go.opentelemetry.io/collector/pdata from 1.42.0 to 1.43.0 ([#141](https://github.com/openkcm/common-sdk/issues/141)) ([2f25d93](https://github.com/openkcm/common-sdk/commit/2f25d93041fb4ad8cd20cc65fdf8f3b1d2d67335))
* **deps:** bump golang.org/x/time from 0.13.0 to 0.14.0 ([#142](https://github.com/openkcm/common-sdk/issues/142)) ([1b5cb2f](https://github.com/openkcm/common-sdk/commit/1b5cb2f11e0b2fb2c1093d8bd46985f52a5cb9ae))
* **deps:** bump google.golang.org/grpc from 1.75.1 to 1.76.0 ([#140](https://github.com/openkcm/common-sdk/issues/140)) ([5910ed7](https://github.com/openkcm/common-sdk/commit/5910ed7c0fe1f76e26bdb597e577c88b9c8b50a8))

## [1.4.6](https://github.com/openkcm/common-sdk/compare/v1.4.5...v1.4.6) (2025-10-07)


### Bug Fixes

* add configurable config file ([#136](https://github.com/openkcm/common-sdk/issues/136)) ([04423f2](https://github.com/openkcm/common-sdk/commit/04423f265e94013d17c0ad3cad1552895c7c0b9c))
* cover on loading data for new included yaml format ([#138](https://github.com/openkcm/common-sdk/issues/138)) ([0f4f217](https://github.com/openkcm/common-sdk/commit/0f4f21724886bc52998039d6e383dfb1952773e6))

## [1.4.5](https://github.com/openkcm/common-sdk/compare/v1.4.4...v1.4.5) (2025-10-03)


### Bug Fixes

* common grpc and fs updates ([#135](https://github.com/openkcm/common-sdk/issues/135)) ([e11896a](https://github.com/openkcm/common-sdk/commit/e11896ac611495eb9735e46b1252fc9a920aa8dc))

## [1.4.4](https://github.com/openkcm/common-sdk/compare/v1.4.3...v1.4.4) (2025-09-29)


### Bug Fixes

* commonfs fixes and introduced a notifier ([#132](https://github.com/openkcm/common-sdk/issues/132)) ([c81ddea](https://github.com/openkcm/common-sdk/commit/c81ddea4e09c5239f14d1667573e6b00b6df49e1))

## [1.4.3](https://github.com/openkcm/common-sdk/compare/v1.4.2...v1.4.3) (2025-09-26)


### Bug Fixes

* add documentation for common fs and storage ([#128](https://github.com/openkcm/common-sdk/issues/128)) ([bd9d329](https://github.com/openkcm/common-sdk/commit/bd9d32937a7b705d8c7f79113d7ba9b87b5b4d83))

## [1.4.2](https://github.com/openkcm/common-sdk/compare/v1.4.1...v1.4.2) (2025-09-25)


### Bug Fixes

* make generic the key value memory storage ([#126](https://github.com/openkcm/common-sdk/issues/126)) ([6679b97](https://github.com/openkcm/common-sdk/commit/6679b97afa097b8a9d7983fa6d08799c29f5ffa8))

## [1.4.1](https://github.com/openkcm/common-sdk/compare/v1.4.0...v1.4.1) (2025-09-25)


### Bug Fixes

* refactor the common file system watcher ([#124](https://github.com/openkcm/common-sdk/issues/124)) ([8d1dbf4](https://github.com/openkcm/common-sdk/commit/8d1dbf4a547ec07a98f8e0d0d905b3827aab57aa))

## [1.4.0](https://github.com/openkcm/common-sdk/compare/v1.3.0...v1.4.0) (2025-09-22)


### Features

* add filesystem watcher and notify which file was modified over the handlers ([#121](https://github.com/openkcm/common-sdk/issues/121)) ([39b341e](https://github.com/openkcm/common-sdk/commit/39b341e8baa5c1cda0df9652ca7c88e03f183ce3))
* add issuer to clientdata ([#118](https://github.com/openkcm/common-sdk/issues/118)) ([510ca0c](https://github.com/openkcm/common-sdk/commit/510ca0cdfec22ae71ae27f959a9ed438fd5e70e8))


### Bug Fixes

* build information is passed as base64(&lt;encoded value&gt;) ([#120](https://github.com/openkcm/common-sdk/issues/120)) ([e905671](https://github.com/openkcm/common-sdk/commit/e905671f12e1f7ffae0fffb34e82d9fafdb6f84b))

## [1.3.0](https://github.com/openkcm/common-sdk/compare/v1.2.4...v1.3.0) (2025-09-03)


### Features

* Add log level trace ([#106](https://github.com/openkcm/common-sdk/issues/106)) ([e24c3a4](https://github.com/openkcm/common-sdk/commit/e24c3a47d785573d37dda5cdc138f7d3c58acbf4))
* combine load mtls config ([#90](https://github.com/openkcm/common-sdk/issues/90)) ([f9cf635](https://github.com/openkcm/common-sdk/commit/f9cf6355e2157deeccb898dc955afa79569b171f))


### Bug Fixes

* remove grouping for service environment and name ([#101](https://github.com/openkcm/common-sdk/issues/101)) ([d224657](https://github.com/openkcm/common-sdk/commit/d22465758151309e72500f7d2ed740fae1d186eb))

## [1.2.4](https://github.com/openkcm/common-sdk/compare/v1.2.3...v1.2.4) (2025-08-28)


### Bug Fixes

* change the value to reference for couple functions ([#88](https://github.com/openkcm/common-sdk/issues/88)) ([73cd706](https://github.com/openkcm/common-sdk/commit/73cd706bbaaf6e8569e937b0a90f8e26ff7064f1))

## [1.2.3](https://github.com/openkcm/common-sdk/compare/v1.2.2...v1.2.3) (2025-08-27)


### Bug Fixes

* refactor the oauth2 credentials and add the pointers set of func… ([#85](https://github.com/openkcm/common-sdk/issues/85)) ([4ff75d0](https://github.com/openkcm/common-sdk/commit/4ff75d0f0b36d0269cd52e69b8b6b6c04702494b))

## [1.2.2](https://github.com/openkcm/common-sdk/compare/v1.2.1...v1.2.2) (2025-08-21)


### Bug Fixes

* add the oauth2 base url for fetching the tokens ([#81](https://github.com/openkcm/common-sdk/issues/81)) ([0a139be](https://github.com/openkcm/common-sdk/commit/0a139be660ba60995cde72b80a2a0ba278e80575))

## [1.2.1](https://github.com/openkcm/common-sdk/compare/v1.2.0...v1.2.1) (2025-08-21)


### Bug Fixes

* include the mtls into the oauth2 secret type ([#79](https://github.com/openkcm/common-sdk/issues/79)) ([a88d9f8](https://github.com/openkcm/common-sdk/commit/a88d9f8f41beb3995e897f753d45ed6cc690b0b9))

## [1.2.0](https://github.com/openkcm/common-sdk/compare/v1.1.1...v1.2.0) (2025-08-21)


### Features

* add new type of credentials oauth2 based on client id and clien… ([#76](https://github.com/openkcm/common-sdk/issues/76)) ([280d260](https://github.com/openkcm/common-sdk/commit/280d26008c571dee968e60d32769f42d7893b609))


### Bug Fixes

* adjusts the lints ([#77](https://github.com/openkcm/common-sdk/issues/77)) ([0a0906b](https://github.com/openkcm/common-sdk/commit/0a0906bc306ee1a7474719eec915aa625544f7f5))
* stop error on created status ([3f523cd](https://github.com/openkcm/common-sdk/commit/3f523cdba6db1ec59fd6dc6b094e211da6d1821b))
* stop error on created status ([#74](https://github.com/openkcm/common-sdk/issues/74)) ([3f523cd](https://github.com/openkcm/common-sdk/commit/3f523cdba6db1ec59fd6dc6b094e211da6d1821b))

## [1.1.1](https://github.com/openkcm/common-sdk/compare/v1.1.0...v1.1.1) (2025-07-29)


### Bug Fixes

* move the feature gates field at level of application ([#70](https://github.com/openkcm/common-sdk/issues/70)) ([ad36c84](https://github.com/openkcm/common-sdk/commit/ad36c847e1c998113cd948806d574eb30d1ea4c7))

## [1.1.0](https://github.com/openkcm/common-sdk/compare/v1.0.0...v1.1.0) (2025-07-29)


### Features

* add new set of github actions ([#66](https://github.com/openkcm/common-sdk/issues/66)) ([0e7fc7e](https://github.com/openkcm/common-sdk/commit/0e7fc7e2d9e14928668b95a3ed067242ab7aec9e))


### Bug Fixes

* load environment value from env and value fields ([#67](https://github.com/openkcm/common-sdk/issues/67)) ([90ede9d](https://github.com/openkcm/common-sdk/commit/90ede9d2bc93f8b35c3ec7356a7bd4a707e70e61))
