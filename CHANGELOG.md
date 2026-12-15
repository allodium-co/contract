# Changelog

## [0.13.0](https://github.com/allodium-co/contract/compare/v0.12.0...v0.13.0) (2026-12-15)


### ⚠ BREAKING CHANGES

* **release:** release.Kind, its constants and parser, TargetCustom.Kind, Manifest.CheckSecurityAgainst, ErrInvalidSecurityRelease and ErrUnknownKind are removed, and Manifest.Kind is a plain string.

### Features

* **release:** drop the release kind and add PendingMigrations (ALL-857) ([0be429c](https://github.com/allodium-co/contract/commit/0be429cab80ecb9c108cf92122d28c75f18bdf93))

## [0.12.0](https://github.com/allodium-co/contract/compare/v0.11.0...v0.12.0) (2026-12-13)


### Features

* **release:** add signed release manifest types, validation and TUF target envelope (ALL-804) ([e7c3554](https://github.com/allodium-co/contract/commit/e7c3554c88ed45739a35b58b618b3875872b3af6))
* **release:** add signed release manifest types, validation and TUF target envelope (ALL-804) ([efc1c06](https://github.com/allodium-co/contract/commit/efc1c062681e35f5d7b162021fb49f64c3e5f15d))


### Bug Fixes

* **release:** harden JSON decoding, revocations, security checks, target custom and semver (ALL-804) ([e0305ed](https://github.com/allodium-co/contract/commit/e0305ed2e492b30c303603c8cd425ab47f617979))

## [0.11.0](https://github.com/allodium-co/contract/compare/v0.10.0...v0.11.0) (2026-12-11)


### Features

* **clusterspec:** add coordinator and worker vcpu fields to WarehouseSpec ([28f95a9](https://github.com/allodium-co/contract/commit/28f95a9b2e2d725f66517194ab3a7d2f78b74a7f))
* **clusterspec:** add coordinator and worker vcpu fields to WarehouseSpec (ALL-782) ([dd817ab](https://github.com/allodium-co/contract/commit/dd817ab815d308d3d75d4f593fe47006a136d29c))
* **tokenclaims:** add data-plane token claims, audience format and role enum (ALL-772) ([2e05086](https://github.com/allodium-co/contract/commit/2e05086decc6216eb45e5580b160436e7376c3f4))
* **tokenclaims:** add data-plane token claims, audience format and role enum (ALL-772) ([77a1f66](https://github.com/allodium-co/contract/commit/77a1f667dd8854e305ec6cc965bdf4d5ab652cae))

## [0.10.0](https://github.com/allodium-co/contract/compare/v0.9.0...v0.10.0) (2026-12-09)


### ⚠ BREAKING CHANGES

* **agentpb:** a peer that sends agent frames without the "json" content-subtype can no longer talk to a process importing agentpb. MinSupportedAgentVersion rises to 0.2.0, the first dataplane release whose agent sends "json"; 0.1.0 agents can no longer connect.

### Features

* **agentpb:** stop registering the JSON codec under gRPC's "proto" name ([94fc067](https://github.com/allodium-co/contract/commit/94fc067c3452fc4b3fdf3cea5f10bf3d436d7166))


### Bug Fixes

* **agentpbtest:** record a stream's end before waking frame waiters ([25a7b97](https://github.com/allodium-co/contract/commit/25a7b973450ff7520f66bee0f7d25e5ea8a9fa35))

## [0.9.0](https://github.com/allodium-co/contract/compare/v0.8.0...v0.9.0) (2026-12-09)


### Features

* **agentpb:** register the JSON codec under "json" as well as "proto" (ALL-746) ([7e737db](https://github.com/allodium-co/contract/commit/7e737dbc875dc30fb945fcab73aed546a936b417))
* **agentpb:** register the JSON codec under "json" as well as "proto" (ALL-746) ([e9a4764](https://github.com/allodium-co/contract/commit/e9a4764d96373a08ef3527277de26136524bbcb4))

## [0.8.0](https://github.com/allodium-co/contract/compare/v0.7.0...v0.8.0) (2026-12-09)


### Features

* **agentpbtest:** the fake control plane can ack a usage sample on receipt (ALL-737) ([a492b30](https://github.com/allodium-co/contract/commit/a492b30ea75a042dc718eb4f4270c22e581be3b5))

## [0.7.0](https://github.com/allodium-co/contract/compare/v0.6.0...v0.7.0) (2026-12-08)


### Features

* **clusterspec:** service accounts, gateway keys and last use ([4a67b40](https://github.com/allodium-co/contract/commit/4a67b40d269066c0fcf1dfe58eec4a60a0af3dfe))
* **clusterspec:** service accounts, gateway keys and last use ([cae772a](https://github.com/allodium-co/contract/commit/cae772ab1d7a7f7c7416968de3814a02964b85e6))


### Bug Fixes

* **clusterspec:** fail closed on duplicate and malformed service accounts ([338ae5b](https://github.com/allodium-co/contract/commit/338ae5b194463f397857a28500f4d868578d8f58))

## [0.6.0](https://github.com/allodium-co/contract/compare/v0.5.2...v0.6.0) (2026-11-30)


### Features

* **agentpb:** usage ack from the control plane to the agent ([a190bc6](https://github.com/allodium-co/contract/commit/a190bc619880acdf8415c0e4cc84512eb9e86fab))
* **agentpb:** usage ack from the control plane to the agent ([cc4d416](https://github.com/allodium-co/contract/commit/cc4d4162e51301758f30e1f82ee0fa8642ae9ce3))

## [0.5.2](https://github.com/allodium-co/contract/compare/v0.5.1...v0.5.2) (2026-11-30)


### Bug Fixes

* **clusterspec:** refuse packages that are not Maven coordinates ([4e4b08c](https://github.com/allodium-co/contract/commit/4e4b08c96cc5865db8ebd56e6ad66eac2d429923))
* **clusterspec:** refuse packages that are not Maven coordinates ([a98bda0](https://github.com/allodium-co/contract/commit/a98bda0ce69bd98701a6cb325d602bb462c7a7de))

## [0.5.1](https://github.com/allodium-co/contract/compare/v0.5.0...v0.5.1) (2026-11-30)


### Bug Fixes

* **clusterspec:** refuse memory sizes that are not data sizes ([28b51b4](https://github.com/allodium-co/contract/commit/28b51b402e16af6c8ebcfd96ab10191710fc926b))
* **clusterspec:** refuse memory sizes that are not data sizes ([c851cdd](https://github.com/allodium-co/contract/commit/c851cdd8ffbf0ad1c18a5745d42809b108be876a))

## [0.5.0](https://github.com/allodium-co/contract/compare/v0.4.0...v0.5.0) (2026-11-29)


### Features

* **agentpb:** unattributed compute pod count on usage reports ([433d07f](https://github.com/allodium-co/contract/commit/433d07fd57cc397ebca34a868f412516fa7f296a))
* **agentpb:** unattributed compute pod count on usage reports ([733859d](https://github.com/allodium-co/contract/commit/733859dee4121410898e059602382b99163f5572))

## [0.4.0](https://github.com/allodium-co/contract/compare/v0.3.0...v0.4.0) (2026-11-29)


### Features

* **clusterspec:** tool session idle timeout and idle stop reason ([ca276a5](https://github.com/allodium-co/contract/commit/ca276a5dab15ba2c4c42ffd02f37bd6f2640cd16))
* **clusterspec:** tool session idle timeout and idle stop reason ([8512291](https://github.com/allodium-co/contract/commit/851229183b0db7f74ed1eba6cd5b276bbbb025f5))

## [0.3.0](https://github.com/allodium-co/contract/compare/v0.2.0...v0.3.0) (2026-11-27)


### Features

* **agentpbtest:** fakes of both ends of the agent stream ([4ba5b6f](https://github.com/allodium-co/contract/commit/4ba5b6fdc965d9fb2c2b42411858ed1a54f3c9b7))
* **agentpbtest:** fakes of both ends of the agent stream ([e889b2c](https://github.com/allodium-co/contract/commit/e889b2ca5964db7983798dda5cb847cc84c22e8c))


### Bug Fixes

* **agentpbtest:** wait for later frames and report how a stream ended ([2f8f28b](https://github.com/allodium-co/contract/commit/2f8f28b3372263fa6bbacd83372cd3e558e30d35))

## [0.2.0](https://github.com/allodium-co/contract/compare/v0.1.1...v0.2.0) (2026-11-26)


### Features

* **clusterspec:** add tool sessions to ClusterSpec and ClusterStatus ([74ce0b3](https://github.com/allodium-co/contract/commit/74ce0b32b9e4519d874d2b8083d5549a494ed966))
* **clusterspec:** add tool sessions to ClusterSpec and ClusterStatus ([91f648c](https://github.com/allodium-co/contract/commit/91f648cc98b3566dbfc8c66eba18cc961dc0917c))

## [0.1.1](https://github.com/allodium-co/contract/compare/v0.1.0...v0.1.1) (2026-07-20)


### Bug Fixes

* simplify stream message handling in agent service ([#5](https://github.com/allodium-co/contract/issues/5)) ([75159bf](https://github.com/allodium-co/contract/commit/75159bfad15d98c4525e0d9e22c3faac565bef15))
