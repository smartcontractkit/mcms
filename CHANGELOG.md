# @smartcontractkit/mcms

## [0.59.0](https://github.com/smartcontractkit/mcms/compare/v0.58.0...v0.59.0) (2026-12-24)


### Features

* add TimelockExecutable.isTimelockReadyOrDone() ([#946](https://github.com/smartcontractkit/mcms/issues/946)) ([a9312d5](https://github.com/smartcontractkit/mcms/commit/a9312d5031d2ccad36092d681a7235de08c0a73b))

## [0.58.0](https://github.com/smartcontractkit/mcms/compare/v0.57.0...v0.58.0) (2026-12-16)


### Features

* **solana:** send transactions over the legacy size limit as v1 transactions ([#941](https://github.com/smartcontractkit/mcms/issues/941)) ([85bb271](https://github.com/smartcontractkit/mcms/commit/85bb27109a8166a32e549ae70585cf089bbc69a7))

## [0.57.0](https://github.com/smartcontractkit/mcms/compare/v0.56.3...v0.57.0) (2026-12-07)


### Features

* **stellar:** create Timelock through its constructor ([#933](https://github.com/smartcontractkit/mcms/issues/933)) ([984994c](https://github.com/smartcontractkit/mcms/commit/984994cdf19d5b5dcfd59e26d8e5d3f2a2a46027))


### Bug Fixes

* **deps:** bump chainlink-ton for legacy getOpPendingInfo ([#938](https://github.com/smartcontractkit/mcms/issues/938)) ([6c017bc](https://github.com/smartcontractkit/mcms/commit/6c017bc32d34ff262c9eea945fde1e494a324096))

## [0.56.3](https://github.com/smartcontractkit/mcms/compare/v0.56.2...v0.56.3) (2026-11-30)


### Bug Fixes

* **solana:** treat missing timelock operation PDA as not pending/ready/done ([#924](https://github.com/smartcontractkit/mcms/issues/924)) ([dcce552](https://github.com/smartcontractkit/mcms/commit/dcce552312c2a1dbfcd8c69ce8053c24139f8562))

## [0.56.2](https://github.com/smartcontractkit/mcms/compare/v0.56.1...v0.56.2) (2026-11-20)


### Bug Fixes

* add hints and better error decoding for gas/funding related errors ([#864](https://github.com/smartcontractkit/mcms/issues/864)) ([465f4a0](https://github.com/smartcontractkit/mcms/commit/465f4a0a6c336bf4d32750eaee8160530a5ebecf))
* **evm:** match legacy and rebuilt CallProxy when decoding revert reason ([#921](https://github.com/smartcontractkit/mcms/issues/921)) ([1d44ace](https://github.com/smartcontractkit/mcms/commit/1d44ace6481c115e679763723a988506c986d06d))

## [0.56.1](https://github.com/smartcontractkit/mcms/compare/v0.56.0...v0.56.1) (2026-10-08)


### Bug Fixes

* **stellar:** honor chain metadata config version in SetRoot ([#886](https://github.com/smartcontractkit/mcms/issues/886)) ([bc7ef83](https://github.com/smartcontractkit/mcms/commit/bc7ef8347c3cd164f4d04ba3ee508e9cd87c6c95))

## [0.56.0](https://github.com/smartcontractkit/mcms/compare/v0.55.2...v0.56.0) (2026-10-02)


### Features

* add RoleMetadataDeriver interfaces and chainwrappers ([#874](https://github.com/smartcontractkit/mcms/issues/874)) ([7fc1ff4](https://github.com/smartcontractkit/mcms/commit/7fc1ff4dd8eb2fd83407e76a49a707a39e89b268))
* **aptos:** implement RoleMetadataDeriver ([#878](https://github.com/smartcontractkit/mcms/issues/878)) ([1d846e2](https://github.com/smartcontractkit/mcms/commit/1d846e29ab15b9771aa5542e88286765162c5c48))
* **canton:** implement RoleMetadataDeriver ([#883](https://github.com/smartcontractkit/mcms/issues/883)) ([6adddec](https://github.com/smartcontractkit/mcms/commit/6adddec68b709cb3440fdffb33fb14ef2af41c78))
* **evm:** metadata deriver evm ([#876](https://github.com/smartcontractkit/mcms/issues/876)) ([a05f590](https://github.com/smartcontractkit/mcms/commit/a05f590fe06d1eff01eb4495202411dc0f6790b5))
* **solana:** implement RoleMetadataDeriver ([#877](https://github.com/smartcontractkit/mcms/issues/877)) ([d2fd761](https://github.com/smartcontractkit/mcms/commit/d2fd7619c3f9fb8a968977c3ff86801ab57e9584))
* **stellar:** implement RoleMetadataDeriver ([#882](https://github.com/smartcontractkit/mcms/issues/882)) ([ae65bd2](https://github.com/smartcontractkit/mcms/commit/ae65bd21df24fa70ed93d79aa86eb2eb04cc6469))
* **sui:** implement RoleMetadataDeriver ([#880](https://github.com/smartcontractkit/mcms/issues/880)) ([3c0ecc3](https://github.com/smartcontractkit/mcms/commit/3c0ecc3a3ab2b9c220034bd1c386e6bb474a1db0))
* **ton:** implement RoleMetadataDeriver ([#881](https://github.com/smartcontractkit/mcms/issues/881)) ([d7b6988](https://github.com/smartcontractkit/mcms/commit/d7b69889c928e809230c1e59bf8189b42f31265c))

## [0.55.2](https://github.com/smartcontractkit/mcms/compare/v0.55.1...v0.55.2) (2026-09-16)


### Bug Fixes

* **stellar:** reject unsupported timelock executor role and validate stellar proposal fields ([#855](https://github.com/smartcontractkit/mcms/issues/855)) ([889e14e](https://github.com/smartcontractkit/mcms/commit/889e14ec9b8266c9dd08087692de1dceed7c53fc))

## [0.55.1](https://github.com/smartcontractkit/mcms/compare/v0.55.0...v0.55.1) (2026-09-09)


### Bug Fixes

* **evm:** don't override gasLimit+gasPrice when not set in chainMetadata ([#849](https://github.com/smartcontractkit/mcms/issues/849)) ([e539861](https://github.com/smartcontractkit/mcms/commit/e5398619dd9348643849c7126381a2ca5d87afd8))

## [0.55.0](https://github.com/smartcontractkit/mcms/compare/v0.54.0...v0.55.0) (2026-09-01)


### Features

* **sdk/stellar:** Ilija/stellar sdk 07 stellar deployers ([#844](https://github.com/smartcontractkit/mcms/issues/844)) ([bef7af6](https://github.com/smartcontractkit/mcms/commit/bef7af6e18f9520e8af69a3fa25f5223e862a44f))

## [0.54.0](https://github.com/smartcontractkit/mcms/compare/v0.53.0...v0.54.0) (2026-08-25)


### Features

* **canton:** bump chainlink-canton to v2 ([#839](https://github.com/smartcontractkit/mcms/issues/839)) ([2cfbd80](https://github.com/smartcontractkit/mcms/commit/2cfbd808785fa34846147ee8c306f43f07d9b3a0))
* **sdk/stellar:** add ConfigTransformer and Configurer ([#831](https://github.com/smartcontractkit/mcms/issues/831)) ([ca3600d](https://github.com/smartcontractkit/mcms/commit/ca3600de93253188b0ce0164311d42aac4f4d330))
* **sdk/stellar:** add Inspector and Executor ([#833](https://github.com/smartcontractkit/mcms/issues/833)) ([0c2e84f](https://github.com/smartcontractkit/mcms/commit/0c2e84f2a0c0270cfbb1c04a32f9912c8d915381))
* **sdk/stellar:** Add stellar sdk mocks and tests for invoker and bump stellar go native sdk ([#837](https://github.com/smartcontractkit/mcms/issues/837)) ([db02c1e](https://github.com/smartcontractkit/mcms/commit/db02c1e0883728d2adbc71f2f28c55496cb16163))
* **sdk/stellar:** add timelock interfaces and wire into chainwrappers factory ([#830](https://github.com/smartcontractkit/mcms/issues/830)) ([d77dfa2](https://github.com/smartcontractkit/mcms/commit/d77dfa2efba30802d02393b5818503965db56e80))
* **sdk/stellar:** add timelock interfaces and wire into chainwrappers factory ([#834](https://github.com/smartcontractkit/mcms/issues/834)) ([0e8343d](https://github.com/smartcontractkit/mcms/commit/0e8343d8e57b7f4d639466e2245e284c8fe5a957))

## [0.53.0](https://github.com/smartcontractkit/mcms/compare/v0.52.1...v0.53.0) (2026-08-18)


### Features

* Add TimelockConfigurer.GrantRole support for TON ([#821](https://github.com/smartcontractkit/mcms/issues/821)) ([541ae5d](https://github.com/smartcontractkit/mcms/commit/541ae5d04e7fe9aa90d75fafef1df4fd0b7984ec))

## [0.52.1](https://github.com/smartcontractkit/mcms/compare/v0.52.0...v0.52.1) (2026-08-13)


### Bug Fixes

* **evm:** update CallProxy bindings ([#824](https://github.com/smartcontractkit/mcms/issues/824)) ([8e40a43](https://github.com/smartcontractkit/mcms/commit/8e40a43d4827e35baf56a3c51a920dfe2baaafcd))

## [0.52.0](https://github.com/smartcontractkit/mcms/compare/v0.51.0...v0.52.0) (2026-07-14)


### Features

* add ExecutePayer field in chain metadata for setting solana execute accounts [CLD-3046] ([#814](https://github.com/smartcontractkit/mcms/issues/814)) ([4e1ae4b](https://github.com/smartcontractkit/mcms/commit/4e1ae4b3e7d2a2941d33f6db1280c66ab555539f))

## [0.51.0](https://github.com/smartcontractkit/mcms/compare/v0.50.1...v0.51.0) (2026-07-07)


### Features

* add `BuildTimelockInspectors` helper to chainwrappers package ([#809](https://github.com/smartcontractkit/mcms/issues/809)) ([26d7de3](https://github.com/smartcontractkit/mcms/commit/26d7de3785df3ef150638bb9fbd39c5a167bb5d5))

## [0.50.1](https://github.com/smartcontractkit/mcms/compare/v0.50.0...v0.50.1) (2026-06-30)


### Bug Fixes

* **deps:** bump chainlink-sui ([#802](https://github.com/smartcontractkit/mcms/issues/802)) ([4fdd6c3](https://github.com/smartcontractkit/mcms/commit/4fdd6c33efafc1eafb30374773879d51d0dea310))

## [0.50.0](https://github.com/smartcontractkit/mcms/compare/v0.49.1...v0.50.0) (2026-06-29)


### Features

* add solana grant role implementation ([#797](https://github.com/smartcontractkit/mcms/issues/797)) ([16a17e1](https://github.com/smartcontractkit/mcms/commit/16a17e1121e4aeb858f082ffdf53e202f25405da))

## [0.49.1](https://github.com/smartcontractkit/mcms/compare/v0.49.0...v0.49.1) (2026-06-29)


### Bug Fixes

* increase sui upgrade gas budget ([#798](https://github.com/smartcontractkit/mcms/issues/798)) ([e287f7a](https://github.com/smartcontractkit/mcms/commit/e287f7a76884151b68a75cf02393519b70e0f563))

## [0.49.0](https://github.com/smartcontractkit/mcms/compare/v0.48.0...v0.49.0) (2026-06-26)


### Features

* add timelock grant role functionality ([#794](https://github.com/smartcontractkit/mcms/issues/794)) ([50f7fce](https://github.com/smartcontractkit/mcms/commit/50f7fce7e0174370c643e5ec73b8c6e9a30175e2))

## [0.48.0](https://github.com/smartcontractkit/mcms/compare/v0.47.1...v0.48.0) (2026-06-11)


### Features

* Additional readAs fields  ([#784](https://github.com/smartcontractkit/mcms/issues/784)) ([856384f](https://github.com/smartcontractkit/mcms/commit/856384f2ce7062a0069e4153a33875dd39050532))

## [0.47.1](https://github.com/smartcontractkit/mcms/compare/v0.47.0...v0.47.1) (2026-06-09)


### Bug Fixes

* **canton:** register split MCMS api/core encoders in proposal decoder ([#782](https://github.com/smartcontractkit/mcms/issues/782)) ([31bac06](https://github.com/smartcontractkit/mcms/commit/31bac0663283b4dd790f3665ea9d7ec3b8d445ce))

## [0.47.0](https://github.com/smartcontractkit/mcms/compare/v0.46.0...v0.47.0) (2026-06-08)


### Features

* Canton MCMS Proposal Decoder ([f04dab0](https://github.com/smartcontractkit/mcms/commit/f04dab03e98eac79861b25e2361c2f67c4bc1023))
* **canton:** add proposal decoder ([#778](https://github.com/smartcontractkit/mcms/issues/778)) ([f04dab0](https://github.com/smartcontractkit/mcms/commit/f04dab03e98eac79861b25e2361c2f67c4bc1023))

## [0.46.0](https://github.com/smartcontractkit/mcms/compare/v0.45.1...v0.46.0) (2026-06-05)


### Features

* **canton:** integrate Canton support ([#613](https://github.com/smartcontractkit/mcms/issues/613)) ([d1e8d62](https://github.com/smartcontractkit/mcms/commit/d1e8d620ac8aca4a48ab1083d68220ee37b8acca))


### Bug Fixes

* replace sender to timelock address during error decoding ([#775](https://github.com/smartcontractkit/mcms/issues/775)) ([7da8a8e](https://github.com/smartcontractkit/mcms/commit/7da8a8eec3726c1ec2654c8a2fc533d209b98dd7))

## [0.45.1](https://github.com/smartcontractkit/mcms/compare/v0.45.0...v0.45.1) (2026-05-27)


### Miscellaneous

* release 0.45.1 ([#768](https://github.com/smartcontractkit/mcms/issues/768)) ([018741c](https://github.com/smartcontractkit/mcms/commit/018741c5af04f2a7198c7fdb908e8d11f82c8fd6))

## [0.45.0](https://github.com/smartcontractkit/mcms/compare/v0.44.0...v0.45.0) (2026-05-18)


### Features

* [NONEVM-4520] ContractVersion in OperationMetadata ([#751](https://github.com/smartcontractkit/mcms/issues/751)) ([f2eaf56](https://github.com/smartcontractkit/mcms/commit/f2eaf568d95024acca057b26528779f246e389e1))

## [0.44.0](https://github.com/smartcontractkit/mcms/compare/v0.43.0...v0.44.0) (2026-05-15)


### Features

* [NONEVM-4520] ContractTypeAndVersion in OperationMetadata ([#751](https://github.com/smartcontractkit/mcms/issues/751)) ([16b18da](https://github.com/smartcontractkit/mcms/commit/16b18dab10da43769636361a32525db3b57ffe99))
* support latest chain selectors in v1.0.100 ([#753](https://github.com/smartcontractkit/mcms/issues/753)) ([f5df18e](https://github.com/smartcontractkit/mcms/commit/f5df18eb1d2bcec295c8041fe69be75b0f05ab6a))

## 0.43.0

### Minor Changes

- [#735](https://github.com/smartcontractkit/mcms/pull/735) [`3b6fe74`](https://github.com/smartcontractkit/mcms/commit/3b6fe74ad9b88fe196f36d03826f950fef443d9b) Thanks [@ecPablo](https://github.com/ecPablo)! - bump go version to 1.26.2

### Patch Changes

- [#730](https://github.com/smartcontractkit/mcms/pull/730) [`888e436`](https://github.com/smartcontractkit/mcms/commit/888e436483abcefd823086dd31bcc90fe79d5e8d) Thanks [@FelixFan1992](https://github.com/FelixFan1992)! - add stellar encoder support

## 0.42.0

### Minor Changes

- [#715](https://github.com/smartcontractkit/mcms/pull/715) [`2c44f42`](https://github.com/smartcontractkit/mcms/commit/2c44f42971443722f7ad9085da65645fa883fc88) Thanks [@ChrisAmora](https://github.com/ChrisAmora)! - Add chainwrappers timelock configurer helpers across supported chain families and add Aptos, Sui, and TON E2E coverage for timelock delay updates.

### Patch Changes

- [#721](https://github.com/smartcontractkit/mcms/pull/721) [`172601a`](https://github.com/smartcontractkit/mcms/commit/172601a035251e63eadc31509629296c17e56080) Thanks [@FelixFan1992](https://github.com/FelixFan1992)! - update chainlink-sui and ctf framework

- [#719](https://github.com/smartcontractkit/mcms/pull/719) [`c45535a`](https://github.com/smartcontractkit/mcms/commit/c45535ae1e8ab6ed536b12ec62605d9e23b6a8a8) Thanks [@jkongie](https://github.com/jkongie)! - Add signature recovery helpers, `QuorumMet`, and clearer config docs

## 0.41.1

### Patch Changes

- [#710](https://github.com/smartcontractkit/mcms/pull/710) [`5699a9f`](https://github.com/smartcontractkit/mcms/commit/5699a9fbd852b22aeaee972c39cdb0d95a09a990) Thanks [@FelixFan1992](https://github.com/FelixFan1992)! - update sui

## 0.41.0

### Minor Changes

- [#707](https://github.com/smartcontractkit/mcms/pull/707) [`791471f`](https://github.com/smartcontractkit/mcms/commit/791471f10b7cdec9d6970c10ac5c37d9bc898675) Thanks [@RodrigoAD](https://github.com/RodrigoAD)! - Add ability to target Sui upgraded contracts

## 0.40.4

### Patch Changes

- [#705](https://github.com/smartcontractkit/mcms/pull/705) [`dc47327`](https://github.com/smartcontractkit/mcms/commit/dc47327462d74565bc4f4c6890f2ac38382a75de) Thanks [@FelixFan1992](https://github.com/FelixFan1992)! - remove replace in go mod

## 0.40.3

### Patch Changes

- [#703](https://github.com/smartcontractkit/mcms/pull/703) [`580a2ac`](https://github.com/smartcontractkit/mcms/commit/580a2ac8145ea4d279681cd5b24c62b09daab471) Thanks [@FelixFan1992](https://github.com/FelixFan1992)! - update SUI CLI version

## 0.40.2

### Patch Changes

- [#701](https://github.com/smartcontractkit/mcms/pull/701) [`69e57b0`](https://github.com/smartcontractkit/mcms/commit/69e57b08b2b9edb2ab60c58a442f928ec205a9d9) Thanks [@FelixFan1992](https://github.com/FelixFan1992)! - update chainlink-sui version

## 0.40.1

### Patch Changes

- [#695](https://github.com/smartcontractkit/mcms/pull/695) [`5d0e94e`](https://github.com/smartcontractkit/mcms/commit/5d0e94ea6d17948f48f744beda1e7db4fddba3d6) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix: partially revert #684 and remove OperationID from Op types

## 0.40.0

### Minor Changes

- [#670](https://github.com/smartcontractkit/mcms/pull/670) [`77a6110`](https://github.com/smartcontractkit/mcms/commit/77a6110a9e4054a3ca309405b7de3df769fd5f06) Thanks [@jkongie](https://github.com/jkongie)! - Add `ProposalKindFromJSON` and `ProposalKindFromJSONString` helpers

  Adds two new functions to extract a `ProposalKind` from a JSON representation of a `Proposal` or `TimelockProposal`.

### Patch Changes

- [#696](https://github.com/smartcontractkit/mcms/pull/696) [`f7d4bee`](https://github.com/smartcontractkit/mcms/commit/f7d4bee82df5d5191e0301050d2914c1e8a17a51) Thanks [@FelixFan1992](https://github.com/FelixFan1992)! - update sui package resolution

## 0.39.0

### Minor Changes

- [#684](https://github.com/smartcontractkit/mcms/pull/684) [`aef0e32`](https://github.com/smartcontractkit/mcms/commit/aef0e32f8b860ddef251dbb77fccf2acde92c426) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - feat: add an `OperationID` field to the Operation types

### Patch Changes

- [#680](https://github.com/smartcontractkit/mcms/pull/680) [`b439d72`](https://github.com/smartcontractkit/mcms/commit/b439d7234691c008ccf3a570e5682d7cec5077a8) Thanks [@FelixFan1992](https://github.com/FelixFan1992)! - remove unused function

## 0.38.2

### Patch Changes

- [#676](https://github.com/smartcontractkit/mcms/pull/676) [`ff96b5b`](https://github.com/smartcontractkit/mcms/commit/ff96b5bd7be5fd3c406863af8095107b4d2c9a3f) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - feat: add role conversion helper to aptos sdk

## 0.38.1

### Patch Changes

- [#674](https://github.com/smartcontractkit/mcms/pull/674) [`1f9d636`](https://github.com/smartcontractkit/mcms/commit/1f9d6360e50520e107e681b489992fd7f8bc89ae) Thanks [@FelixFan1992](https://github.com/FelixFan1992)! - fix up factory and timelock executable

## 0.38.0

### Minor Changes

- [#668](https://github.com/smartcontractkit/mcms/pull/668) [`3977e3a`](https://github.com/smartcontractkit/mcms/commit/3977e3af435bd0e7ba150a3a93e02a60e64f39ab) Thanks [@FelixFan1992](https://github.com/FelixFan1992)! - support Aptos curse mcms in timelock

## 0.37.1

### Patch Changes

- [#666](https://github.com/smartcontractkit/mcms/pull/666) [`dc1d043`](https://github.com/smartcontractkit/mcms/commit/dc1d043d73fe4e1f66514541c7077cb050433ef3) Thanks [@FelixFan1992](https://github.com/FelixFan1992)! - build aptos executor with mcms type

## 0.37.0

### Minor Changes

- [#664](https://github.com/smartcontractkit/mcms/pull/664) [`378c6d5`](https://github.com/smartcontractkit/mcms/commit/378c6d5164458a61530b951c1b802dd0bf8953ab) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - feat: add chainwrappers.BuildExecutors supporting EVM gas params

## 0.36.4

### Patch Changes

- [#650](https://github.com/smartcontractkit/mcms/pull/650) [`c037579`](https://github.com/smartcontractkit/mcms/commit/c037579efe47fb441d87e7deb7c2d7d2f1321550) Thanks [@ecPablo](https://github.com/ecPablo)! - fix garbage characters getting printed in the derivation path during ledger signing

- [#663](https://github.com/smartcontractkit/mcms/pull/663) [`279dae9`](https://github.com/smartcontractkit/mcms/commit/279dae9c39af976245ac84b7ead7e8a52f37dc19) Thanks [@FelixFan1992](https://github.com/FelixFan1992)! - make executor interface backwards compatible

- [#658](https://github.com/smartcontractkit/mcms/pull/658) [`f3650e8`](https://github.com/smartcontractkit/mcms/commit/f3650e8fcc978d5078b92d4e6b574fca959a9ddf) Thanks [@FelixFan1992](https://github.com/FelixFan1992)! - enhance the aptos mcms inspector with different mcms (regular and curse)

## 0.36.3

### Patch Changes

- [#645](https://github.com/smartcontractkit/mcms/pull/645) [`93369ca`](https://github.com/smartcontractkit/mcms/commit/93369ca34d3f361e120a9b7e0028086d1e229736) Thanks [@huangzhen1997](https://github.com/huangzhen1997)! - Comment out randomQuery ID for TON timelock converter to have static proposal hash

## 0.36.2

### Patch Changes

- [#638](https://github.com/smartcontractkit/mcms/pull/638) [`94dfd62`](https://github.com/smartcontractkit/mcms/commit/94dfd62257d0cef9946a104b406cbfd5b3502962) Thanks [@krebernisak](https://github.com/krebernisak)! - Add TON option to buildTimelockConverters

- [#638](https://github.com/smartcontractkit/mcms/pull/638) [`94dfd62`](https://github.com/smartcontractkit/mcms/commit/94dfd62257d0cef9946a104b406cbfd5b3502962) Thanks [@krebernisak](https://github.com/krebernisak)! - Bump ghcr.io/neodix42/mylocalton-docker:v4.0.0 - speedup

## 0.36.1

### Patch Changes

- [#635](https://github.com/smartcontractkit/mcms/pull/635) [`4be4e75`](https://github.com/smartcontractkit/mcms/commit/4be4e75afdc5fd4a00f3520ab81b40a5f572a629) Thanks [@ecPablo](https://github.com/ecPablo)! - add error details on remote chain selectors api

- [#633](https://github.com/smartcontractkit/mcms/pull/633) [`d34ae76`](https://github.com/smartcontractkit/mcms/commit/d34ae76388f139c303c386ab6e6350e860b6af9c) Thanks [@krebernisak](https://github.com/krebernisak)! - Bump github.com/smartcontractkit/chainlink-ton to 054376f21418

## 0.36.0

### Minor Changes

- [#614](https://github.com/smartcontractkit/mcms/pull/614) [`13c0665`](https://github.com/smartcontractkit/mcms/commit/13c0665b7846b604e5ddf422b93762b51ba85e26) Thanks [@ecPablo](https://github.com/ecPablo)! - feat: add remote chain selectors API

### Patch Changes

- [#615](https://github.com/smartcontractkit/mcms/pull/615) [`043ba6d`](https://github.com/smartcontractkit/mcms/commit/043ba6dd2e73ea4a3adb11d3f4c86576cc703733) Thanks [@krebernisak](https://github.com/krebernisak)! - Bump smartcontractkit/chainlink-ton - improve trace tracking

- [#615](https://github.com/smartcontractkit/mcms/pull/615) [`043ba6d`](https://github.com/smartcontractkit/mcms/commit/043ba6dd2e73ea4a3adb11d3f4c86576cc703733) Thanks [@krebernisak](https://github.com/krebernisak)! - Bump ghcr.io/neodix42/mylocalton-docker:v3.99 - speedup

- [#617](https://github.com/smartcontractkit/mcms/pull/617) [`b68b54b`](https://github.com/smartcontractkit/mcms/commit/b68b54b6e8d024f4e66c56c32e086e679a1f249f) Thanks [@krebernisak](https://github.com/krebernisak)! - Revert chainlink-ccip/chains/solana to 85accaf3d28d (availabel contract release)

## 0.35.0

### Minor Changes

- [#586](https://github.com/smartcontractkit/mcms/pull/586) [`19074d4`](https://github.com/smartcontractkit/mcms/commit/19074d4019d02a236f4c54669daff8c9e110c09b) Thanks [@krebernisak](https://github.com/krebernisak)! - Update to latest chainlink-ton MCMS contracts version + misc fixes/improvements

### Patch Changes

- [#603](https://github.com/smartcontractkit/mcms/pull/603) [`2cd7db1`](https://github.com/smartcontractkit/mcms/commit/2cd7db171382385d0bc9e3099eef2ea8248ae622) Thanks [@krebernisak](https://github.com/krebernisak)! - Add wait (pending op) support for TON executors

- [#610](https://github.com/smartcontractkit/mcms/pull/610) [`95b0666`](https://github.com/smartcontractkit/mcms/commit/95b06665fbee59ee5140d5e60dc1766346615af8) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - chore: add sui and ton to chainwrappers helpers

- [#611](https://github.com/smartcontractkit/mcms/pull/611) [`94f50e5`](https://github.com/smartcontractkit/mcms/commit/94f50e5011f831cbb9a32ee849a7ed384d82f0cb) Thanks [@RodrigoAD](https://github.com/RodrigoAD)! - Bumps chainlink-sui version

- [#607](https://github.com/smartcontractkit/mcms/pull/607) [`40f2af0`](https://github.com/smartcontractkit/mcms/commit/40f2af06bc327ee4993420c9cfde3557e46f6884) Thanks [@patricios-space](https://github.com/patricios-space)! - Bump chainlink-ton version to latest (642f6eb)

## 0.34.0

### Minor Changes

- [#585](https://github.com/smartcontractkit/mcms/pull/585) [`1b3c2eb`](https://github.com/smartcontractkit/mcms/commit/1b3c2ebcc0da5deb7e0ea821c4ce7a1af6fb7082) Thanks [@ecPablo](https://github.com/ecPablo)! - add get opcount helper

## 0.33.0

### Minor Changes

- [#486](https://github.com/smartcontractkit/mcms/pull/486) [`e631525`](https://github.com/smartcontractkit/mcms/commit/e63152532517fa5b45bf3a7b9b9c41dfea36c5a0) Thanks [@krebernisak](https://github.com/krebernisak)! - Add TON implementation and unit/e2e tests

- [#579](https://github.com/smartcontractkit/mcms/pull/579) [`f3e418e`](https://github.com/smartcontractkit/mcms/commit/f3e418e6dcb3ee60a77d894bbbf0664baab00f74) Thanks [@ecPablo](https://github.com/ecPablo)! - add timelock converter and inspector helpers

### Patch Changes

- [#576](https://github.com/smartcontractkit/mcms/pull/576) [`0152e62`](https://github.com/smartcontractkit/mcms/commit/0152e6244da3119717b7cbe979dff046d6270a47) Thanks [@ecPablo](https://github.com/ecPablo)! - update TimelockConverter in evm to use non-pointer receiver

## 0.32.0

### Minor Changes

- [#571](https://github.com/smartcontractkit/mcms/pull/571) [`141dc6f`](https://github.com/smartcontractkit/mcms/commit/141dc6fceb2a194524ab36bb7addbe37eb28e9a5) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - chore: bump version

## 0.31.1

### Patch Changes

- [#552](https://github.com/smartcontractkit/mcms/pull/552) [`58a1ff8`](https://github.com/smartcontractkit/mcms/commit/58a1ff81c3c4b379e194c1dac99529ab64565fb8) Thanks [@ecPablo](https://github.com/ecPablo)! - rename DecodedError field to RawDecodedError

## 0.31.0

### Minor Changes

- [#547](https://github.com/smartcontractkit/mcms/pull/547) [`ac20450`](https://github.com/smartcontractkit/mcms/commit/ac2045096b999fbe1f138eadc05a0d01ae1ca14e) Thanks [@ecPablo](https://github.com/ecPablo)! - improve error decoding in transaction reversion for executors in evm sdk

## 0.30.3

### Patch Changes

- [#539](https://github.com/smartcontractkit/mcms/pull/539) [`b5515e2`](https://github.com/smartcontractkit/mcms/commit/b5515e25ebc1f30637269292c61464c7834bccc4) Thanks [@jkongie](https://github.com/jkongie)! - Bump chain-selectors dependency to v1.0.81

## 0.30.2

### Patch Changes

- [#532](https://github.com/smartcontractkit/mcms/pull/532) [`988f531`](https://github.com/smartcontractkit/mcms/commit/988f5319936fc32417c89b1fb680d00cc2e559f1) Thanks [@JohnChangUK](https://github.com/JohnChangUK)! - Bump chainlink sui version

## 0.30.1

### Patch Changes

- [#526](https://github.com/smartcontractkit/mcms/pull/526) [`92ba137`](https://github.com/smartcontractkit/mcms/commit/92ba1373ef5437d2f3a85dbfa7452b4f74f182af) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - chore: bump chainlink-sui

## 0.30.0

### Minor Changes

- [#523](https://github.com/smartcontractkit/mcms/pull/523) [`574da8e`](https://github.com/smartcontractkit/mcms/commit/574da8e6383f60ef538bdae78a88265789565e13) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - feat: add `executable.TxNonce(i)` method

## 0.29.0

### Minor Changes

- [#512](https://github.com/smartcontractkit/mcms/pull/512) [`a7ac4a4`](https://github.com/smartcontractkit/mcms/commit/a7ac4a4da5effc1eb7186fbcb5c248a353468786) Thanks [@RodrigoAD](https://github.com/RodrigoAD)! - Add support for typeargs in Sui implementation

### Patch Changes

- [#515](https://github.com/smartcontractkit/mcms/pull/515) [`e3ec0b2`](https://github.com/smartcontractkit/mcms/commit/e3ec0b27edc55d14d6ba70ab3e736a39fff3bdb2) Thanks [@friedemannf](https://github.com/friedemannf)! - Add WithDoNotSendInstructionsOnChain to Aptos configurer

## 0.28.0

### Minor Changes

- [#508](https://github.com/smartcontractkit/mcms/pull/508) [`e46e00a`](https://github.com/smartcontractkit/mcms/commit/e46e00ac4f515f18b825271969b4b0d75515acb8) Thanks [@RodrigoAD](https://github.com/RodrigoAD)! - Bumps chainlink-sui version

- [#506](https://github.com/smartcontractkit/mcms/pull/506) [`7637afd`](https://github.com/smartcontractkit/mcms/commit/7637afd4a7dfe93b9fbe6735206d1dc1a2fa4fd8) Thanks [@rodrigombsoares](https://github.com/rodrigombsoares)! - Increase gas budget for SUI

## 0.27.0

### Minor Changes

- [#500](https://github.com/smartcontractkit/mcms/pull/500) [`dc330c2`](https://github.com/smartcontractkit/mcms/commit/dc330c290db01f1c48d42589fc0a5db9601d033c) Thanks [@ecPablo](https://github.com/ecPablo)! - improve error message for check quorum to show offending signature

### Patch Changes

- [#502](https://github.com/smartcontractkit/mcms/pull/502) [`c883009`](https://github.com/smartcontractkit/mcms/commit/c8830096bbccaf7b1ba9f835bff1d5774ee93407) Thanks [@rodrigombsoares](https://github.com/rodrigombsoares)! - fix the execution order of batch calls in Sui

## 0.26.1

### Patch Changes

- [#496](https://github.com/smartcontractkit/mcms/pull/496) [`bb6a47c`](https://github.com/smartcontractkit/mcms/commit/bb6a47c7284c5c7552f37d70c8ff55ec1b0d05a6) Thanks [@RodrigoAD](https://github.com/RodrigoAD)! - Adapt Sui calls to latest contract changes

## 0.26.0

### Minor Changes

- [#480](https://github.com/smartcontractkit/mcms/pull/480) [`4ce2d7a`](https://github.com/smartcontractkit/mcms/commit/4ce2d7a247c7ed4c0f506ae5d93f67842feae9de) Thanks [@JohnChangUK](https://github.com/JohnChangUK)! - add support for Sui contract upgrades operations

### Patch Changes

- [#483](https://github.com/smartcontractkit/mcms/pull/483) [`aabbb32`](https://github.com/smartcontractkit/mcms/commit/aabbb320e004a0d306c0aed2af960767b9178527) Thanks [@RodrigoAD](https://github.com/RodrigoAD)! - add support for any sui mcms receiver function signature

## 0.25.1

### Patch Changes

- [#476](https://github.com/smartcontractkit/mcms/pull/476) [`ad1250c`](https://github.com/smartcontractkit/mcms/commit/ad1250c5842600846c74e67bd4e6efcf2c970132) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - chore: bump chain selectors to v1.0.71

## 0.25.0

### Minor Changes

- [#473](https://github.com/smartcontractkit/mcms/pull/473) [`f81bddb`](https://github.com/smartcontractkit/mcms/commit/f81bddbea933fef1e3654778b6915272d787e4b1) Thanks [@RodrigoAD](https://github.com/RodrigoAD)! - Add object info to sui chain metadata

## 0.24.1

### Patch Changes

- [#469](https://github.com/smartcontractkit/mcms/pull/469) [`c82a8ff`](https://github.com/smartcontractkit/mcms/commit/c82a8ff06c9eb32464fda5b0d1d913267e693de6) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - chore: bump chainlink-sui

- [#470](https://github.com/smartcontractkit/mcms/pull/470) [`9ac4c3c`](https://github.com/smartcontractkit/mcms/commit/9ac4c3c519bbc108f2090a2e7168ae592762afd3) Thanks [@RodrigoAD](https://github.com/RodrigoAD)! - Update Sui metadata hashes and delay time conversion

## 0.24.0

### Minor Changes

- [#464](https://github.com/smartcontractkit/mcms/pull/464) [`80431f2`](https://github.com/smartcontractkit/mcms/commit/80431f23e0b498b978409cb3b4d16ed0f62d7ce1) Thanks [@RodrigoAD](https://github.com/RodrigoAD)! - Add cancellation support in Sui proposals

### Patch Changes

- [#466](https://github.com/smartcontractkit/mcms/pull/466) [`081f622`](https://github.com/smartcontractkit/mcms/commit/081f622ec62206776008e0f4cd07e385933e5a7f) Thanks [@RodrigoAD](https://github.com/RodrigoAD)! - Adapt external calls to new mcms dispatch pattern

## 0.23.0

### Minor Changes

- [#424](https://github.com/smartcontractkit/mcms/pull/424) [`4f868e5`](https://github.com/smartcontractkit/mcms/commit/4f868e5b9cbba8e8e11c731b5cc1dc43b3c1ecaa) Thanks [@RodrigoAD](https://github.com/RodrigoAD)! - Add Sui implementation and e2e tests

### Patch Changes

- [#462](https://github.com/smartcontractkit/mcms/pull/462) [`b7855e0`](https://github.com/smartcontractkit/mcms/commit/b7855e04e27f61c9bd44f7455bc1a8d095f4d350) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix: signatures should be reset when merging proposals

- [#463](https://github.com/smartcontractkit/mcms/pull/463) [`7f151a5`](https://github.com/smartcontractkit/mcms/commit/7f151a56dfc2c7ed3ba8b118d48fc989e6e1dbe8) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix: use deep map merge when merging proposal Metadata

## 0.22.0

### Minor Changes

- [#441](https://github.com/smartcontractkit/mcms/pull/441) [`fdf66b3`](https://github.com/smartcontractkit/mcms/commit/fdf66b3210adc6fdb2b8763bcdedba0dd06ee5bb) Thanks [@ecPablo](https://github.com/ecPablo)! - Adds support for getMinDelay to timelock inspectors on all supported chain families

- [#446](https://github.com/smartcontractkit/mcms/pull/446) [`2e56b50`](https://github.com/smartcontractkit/mcms/commit/2e56b5047882d65a6ba10806062a2200fca716f0) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - feat: implement TimelockProposal.Merge()

- [#450](https://github.com/smartcontractkit/mcms/pull/450) [`6e542cb`](https://github.com/smartcontractkit/mcms/commit/6e542cb9887e246af9c68a2d18cbb4320bda2767) Thanks [@ecPablo](https://github.com/ecPablo)! - feat: add converted operations count function

### Patch Changes

- [#449](https://github.com/smartcontractkit/mcms/pull/449) [`8f14da3`](https://github.com/smartcontractkit/mcms/commit/8f14da380cf1618e169ae08b2c8b2f470d621f60) Thanks [@ecPablo](https://github.com/ecPablo)! - fix: avoid requiring all executors for converters generation

## 0.21.2

### Patch Changes

- [#434](https://github.com/smartcontractkit/mcms/pull/434) [`1e4cc68`](https://github.com/smartcontractkit/mcms/commit/1e4cc687f14d692e5c952149ecaeb4197a1ad8db) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix: check "Meta" attribute when processing a transaction result

## 0.21.1

### Patch Changes

- [#430](https://github.com/smartcontractkit/mcms/pull/430) [`38e8ca4`](https://github.com/smartcontractkit/mcms/commit/38e8ca450284adbc79be5f41cce84d4348ff0d15) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - chore: bump chainlink-ccip/chains/solana to 7f8a0f40

## 0.21.0

### Minor Changes

- [#413](https://github.com/smartcontractkit/mcms/pull/413) [`fe08b88`](https://github.com/smartcontractkit/mcms/commit/fe08b8829cfd7818e04b808f08e5c9d0290b5da8) Thanks [@ecPablo](https://github.com/ecPablo)! - Add labels field to proposal base type

- [#402](https://github.com/smartcontractkit/mcms/pull/402) [`6d53434`](https://github.com/smartcontractkit/mcms/commit/6d53434bdce48425dbdaa47a221a9aabd467a9e6) Thanks [@ecPablo](https://github.com/ecPablo)! - Add AllSigners() function to Config struct.

- [#404](https://github.com/smartcontractkit/mcms/pull/404) [`0d1d460`](https://github.com/smartcontractkit/mcms/commit/0d1d4607524fb8a47e3190e8c78811064a58fa68) Thanks [@ecPablo](https://github.com/ecPablo)! - upgrade golangci lint

### Patch Changes

- [#403](https://github.com/smartcontractkit/mcms/pull/403) [`1dbe8a3`](https://github.com/smartcontractkit/mcms/commit/1dbe8a38aa6b31dbdd2838dbf5d9f850da85320c) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - chore(solana): validate AccessController config multiple accounts

- [#409](https://github.com/smartcontractkit/mcms/pull/409) [`2d2b9ea`](https://github.com/smartcontractkit/mcms/commit/2d2b9ea5c7784a9f49aa5bd399fc860fe58b9f4b) Thanks [@akuzni2](https://github.com/akuzni2)! - Add a getter method to get signer address

## 0.20.2

### Patch Changes

- [#396](https://github.com/smartcontractkit/mcms/pull/396) [`a6ff022`](https://github.com/smartcontractkit/mcms/commit/a6ff022f82a2b10eb7ece0b6507a3a43421e0db1) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix(solana): fix calculation of AppendInstructionData chunk size

- [#378](https://github.com/smartcontractkit/mcms/pull/378) [`571f37b`](https://github.com/smartcontractkit/mcms/commit/571f37bc207b5ece48413b1f764fb7a2f00bd7b9) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix(solana): check current root before calling SetRoot

## 0.20.1

### Patch Changes

- [#385](https://github.com/smartcontractkit/mcms/pull/385) [`4c4a585`](https://github.com/smartcontractkit/mcms/commit/4c4a585eab19cc743b2eb2fb7149f3312d3a85f8) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - chore: cache compiled solana programs in CI

- [#392](https://github.com/smartcontractkit/mcms/pull/392) [`b7948a2`](https://github.com/smartcontractkit/mcms/commit/b7948a228ae1faf333d314c0dfb8ce8e1756fcf4) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix: set CU limit as the maximum (1.4M) to avoid CU errors in mainnet

- [#394](https://github.com/smartcontractkit/mcms/pull/394) [`6ff9d02`](https://github.com/smartcontractkit/mcms/commit/6ff9d024cedb9ac81093442407239d08992405ec) Thanks [@kylesmartin](https://github.com/kylesmartin)! - Support Ledger MMII encoding

## 0.20.0

### Minor Changes

- [#388](https://github.com/smartcontractkit/mcms/pull/388) [`8f66eb2`](https://github.com/smartcontractkit/mcms/commit/8f66eb299b2f3c8901fd4e8688565ce79a72a9f0) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix(solana): use solanacommon.SendTransaction() that supports retries

## 0.19.3

### Patch Changes

- [#384](https://github.com/smartcontractkit/mcms/pull/384) [`80e82ad`](https://github.com/smartcontractkit/mcms/commit/80e82ad071080c870e876d098eba3827a8bcd4ed) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix(solana): use smaller batch "append instruction" chunk size

- [#381](https://github.com/smartcontractkit/mcms/pull/381) [`0b3000a`](https://github.com/smartcontractkit/mcms/commit/0b3000ac7471503e93836a4ecd23b4378555758e) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix(solana): use smaller batch size for the "appendSigner" instructions

## 0.19.2

### Patch Changes

- [#376](https://github.com/smartcontractkit/mcms/pull/376) [`cb1e96a`](https://github.com/smartcontractkit/mcms/commit/cb1e96aeeea47a32d24cabf3b67a2d21013f538e) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - chore: bump chainlink-ccip version

## 0.19.1

### Patch Changes

- [#374](https://github.com/smartcontractkit/mcms/pull/374) [`17381e4`](https://github.com/smartcontractkit/mcms/commit/17381e45d25c8690bee810720024cfb2ea67251b) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix: call ClearSignatures in Solana's SetRoot upon receiving an "account in use" error

## 0.19.0

### Minor Changes

- [#368](https://github.com/smartcontractkit/mcms/pull/368) [`4e53d4d`](https://github.com/smartcontractkit/mcms/commit/4e53d4db82fba9e0907ae3bda6a7adc2dbc6c026) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - feat: add IsOperationPending() and IsChainPending() to TimelockExecutable

## 0.18.0

### Minor Changes

- [#366](https://github.com/smartcontractkit/mcms/pull/366) [`637d057`](https://github.com/smartcontractkit/mcms/commit/637d0578ec656f4eacbfd06f88a01d9bcada5034) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix(solana): fix the accounts added to the BypassExecuteBatch instruction

## 0.17.0

### Minor Changes

- [#355](https://github.com/smartcontractkit/mcms/pull/355) [`28b56e3`](https://github.com/smartcontractkit/mcms/commit/28b56e31d312458457faf12c9e6354018c2c84b2) Thanks [@friedemannf](https://github.com/friedemannf)! - Add Timelock support for Aptos

- [#265](https://github.com/smartcontractkit/mcms/pull/265) [`a51bc1b`](https://github.com/smartcontractkit/mcms/commit/a51bc1bba20e98f14f0973550f90f80fe58dd2a7) Thanks [@friedemannf](https://github.com/friedemannf)! - Add Aptos support

### Patch Changes

- [#350](https://github.com/smartcontractkit/mcms/pull/350) [`46b795b`](https://github.com/smartcontractkit/mcms/commit/46b795bfbb96e826d3c8a6a28e8e1134e71e354d) Thanks [@ecPablo](https://github.com/ecPablo)! - update ledger product ids

## 0.16.1

### Patch Changes

- [#346](https://github.com/smartcontractkit/mcms/pull/346) [`741fc94`](https://github.com/smartcontractkit/mcms/commit/741fc94709beee3bcc15e9c251cc90cd6b82a109) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix: use GetLatestBlockhash to retrive curr. block time in Solana

## 0.16.0

### Minor Changes

- [#342](https://github.com/smartcontractkit/mcms/pull/342) [`58c4da1`](https://github.com/smartcontractkit/mcms/commit/58c4da1ae9c47ef84ab72587e78a5bf3d5993a19) Thanks [@ecPablo](https://github.com/ecPablo)! - Add proposal cancel and bypass helpers

## 0.15.0

### Minor Changes

- [#337](https://github.com/smartcontractkit/mcms/pull/337) [`3965c2d`](https://github.com/smartcontractkit/mcms/commit/3965c2d6d3dba9ef86b3e7917ff9d5227bffc4a5) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - feat: add IsOperationDone and IsChainDone to TimelockExecutable

## 0.14.0

### Minor Changes

- [#309](https://github.com/smartcontractkit/mcms/pull/309) [`d6e3b1d`](https://github.com/smartcontractkit/mcms/commit/d6e3b1d21ab50f31276450f2d4e048c90bb7f126) Thanks [@akhilchainani](https://github.com/akhilchainani)! - Add proposal-level decoding related APIs

- [#335](https://github.com/smartcontractkit/mcms/pull/335) [`8b5981a`](https://github.com/smartcontractkit/mcms/commit/8b5981aa999afb6c42f5f81c0a9e4bc0be563e49) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - fix: add context to NewTimelockExecutable()

## 0.13.0

### Minor Changes

- [#329](https://github.com/smartcontractkit/mcms/pull/329) [`031adfb`](https://github.com/smartcontractkit/mcms/commit/031adfb1038d1716e7620104c5af6ff6b807ce4d) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(solana): override authority on Configurer

## 0.12.3

### Patch Changes

- [#323](https://github.com/smartcontractkit/mcms/pull/323) [`008aec7`](https://github.com/smartcontractkit/mcms/commit/008aec734962e517b5bb9f9cb384c5ac2d08fff8) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - solana: update rootSignaturesPDA to include authority as new seed

- [#324](https://github.com/smartcontractkit/mcms/pull/324) [`fc04e76`](https://github.com/smartcontractkit/mcms/commit/fc04e76deac968504b9af51c7c0862fff809cfd9) Thanks [@ecPablo](https://github.com/ecPablo)! - allow empty accounts in solana additional fields for transactions

## 0.12.2

### Patch Changes

- [#320](https://github.com/smartcontractkit/mcms/pull/320) [`5383734`](https://github.com/smartcontractkit/mcms/commit/53837346adefec47eb0ab92937029f645baaf5a2) Thanks [@ecPablo](https://github.com/ecPablo)! - downgrade chainlink solana

## 0.12.1

### Patch Changes

- [#318](https://github.com/smartcontractkit/mcms/pull/318) [`e19a319`](https://github.com/smartcontractkit/mcms/commit/e19a3192493fd79e6cf79154da5668bb637c254d) Thanks [@akhilchainani](https://github.com/akhilchainani)! - setPredecessors in constructor and refactor

## 0.12.0

### Minor Changes

- [#297](https://github.com/smartcontractkit/mcms/pull/297) [`2a4a443`](https://github.com/smartcontractkit/mcms/commit/2a4a443552b4098fd6fb23055b8ec5a5fabb110b) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix: make predecessors parameter optional on NewProposal and NewTimelockProposal

- [#310](https://github.com/smartcontractkit/mcms/pull/310) [`d5d9b16`](https://github.com/smartcontractkit/mcms/commit/d5d9b166d63330dae68e518e8dcdd0b4744bada9) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - feat: enable calling SetConfig without sending the transaction

- [#301](https://github.com/smartcontractkit/mcms/pull/301) [`d8a156c`](https://github.com/smartcontractkit/mcms/commit/d8a156c94f693bfeaa63b85a21e47ec4b4f1190e) Thanks [@akhilchainani](https://github.com/akhilchainani)! - Expose additional functions to help with proposal decoding

- [#313](https://github.com/smartcontractkit/mcms/pull/313) [`4a4a5b5`](https://github.com/smartcontractkit/mcms/commit/4a4a5b52d56bdc8b1fc810a11dee58bd588d672d) Thanks [@ecPablo](https://github.com/ecPablo)! - Remove dependency of timelock converter in solana with rpc.Client

### Patch Changes

- [#311](https://github.com/smartcontractkit/mcms/pull/311) [`3808de9`](https://github.com/smartcontractkit/mcms/commit/3808de9556cd10fb713b009fa29b5ed859d9ae65) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - Update to latest chainlink-ccip/chains/solana

## 0.11.0

### Minor Changes

- [#295](https://github.com/smartcontractkit/mcms/pull/295) [`29afd9d`](https://github.com/smartcontractkit/mcms/commit/29afd9da94f27be613771f393139d3cb8f1d7ab1) Thanks [@akhilchainani](https://github.com/akhilchainani)! - Add additional isReady helpers to API

## 0.10.1

### Patch Changes

- [#291](https://github.com/smartcontractkit/mcms/pull/291) [`f76ce79`](https://github.com/smartcontractkit/mcms/commit/f76ce79b354e3f50fa00e1d7653990013f6a2955) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - retrigger publishing due to previous failure

## 0.10.0

### Minor Changes

- [#289](https://github.com/smartcontractkit/mcms/pull/289) [`1eeb56a`](https://github.com/smartcontractkit/mcms/commit/1eeb56aee88fb4e13d155892bdd2ea381c04b61d) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - Address latest breaking change (new Operation Enums and Chunk based instructions for timelock converter)

## 0.9.0

### Minor Changes

- [#277](https://github.com/smartcontractkit/mcms/pull/277) [`cb6ea80`](https://github.com/smartcontractkit/mcms/commit/cb6ea802d44766ac03043cc1308565b3880f6d7c) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(solana): simulate executor operation mcms

### Patch Changes

- [#284](https://github.com/smartcontractkit/mcms/pull/284) [`78adad0`](https://github.com/smartcontractkit/mcms/commit/78adad0bb5ad8bbe6e92d757269418504195cf90) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(deps): downgrade geth 1.14.13 -> 1.14.11

## 0.8.0

### Minor Changes

- [#276](https://github.com/smartcontractkit/mcms/pull/276) [`27b77d5`](https://github.com/smartcontractkit/mcms/commit/27b77d5143e48bafc2cb1d1bac6b75389728adc3) Thanks [@akhilchainani](https://github.com/akhilchainani)! - Update constructors to add predecessor proposals for queuing

- [#254](https://github.com/smartcontractkit/mcms/pull/254) [`aad56bd`](https://github.com/smartcontractkit/mcms/commit/aad56bd4a49f703dd9580a6ba0d25abae573cc95) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - feat(solana): add setRoot simulator

- [#279](https://github.com/smartcontractkit/mcms/pull/279) [`3287f3c`](https://github.com/smartcontractkit/mcms/commit/3287f3cf49636f017ef70e88cad68ae4ba535654) Thanks [@ecPablo](https://github.com/ecPablo)! - Fix bug with multichain timelock execution with predecessors calculation

### Patch Changes

- [#274](https://github.com/smartcontractkit/mcms/pull/274) [`28d52c3`](https://github.com/smartcontractkit/mcms/commit/28d52c329b039b6fc94a9e3394b24c564a2e0d5c) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(solana): fix simulator side effect bug

## 0.7.0

### Minor Changes

- [#255](https://github.com/smartcontractkit/mcms/pull/255) [`e38816f`](https://github.com/smartcontractkit/mcms/commit/e38816f21105e33692a21775fb0e7dcafbd34b95) Thanks [@ecPablo](https://github.com/ecPablo)! - Add config transformer functionality for solana.

- [#257](https://github.com/smartcontractkit/mcms/pull/257) [`31f1e09`](https://github.com/smartcontractkit/mcms/commit/31f1e0946a6cef6f1943ea62089c911817ca1e0d) Thanks [@akhilchainani](https://github.com/akhilchainani)! - Return generic transaction object instead of just hash

### Patch Changes

- [#270](https://github.com/smartcontractkit/mcms/pull/270) [`d6d880c`](https://github.com/smartcontractkit/mcms/commit/d6d880c3e8588494677252d1beda490f1455ac92) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix: incorporate timelock converter breaking api changes for scheduled operations

- [#264](https://github.com/smartcontractkit/mcms/pull/264) [`8849c73`](https://github.com/smartcontractkit/mcms/commit/8849c73b095b5c3df881f65fadeddc8c599e72db) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(executor): callproxy as config

- [#216](https://github.com/smartcontractkit/mcms/pull/216) [`a481d17`](https://github.com/smartcontractkit/mcms/commit/a481d174ca83eb11aa6b7b4aff1497ec4fb39da6) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - Fix assignment of `GroupSigners` in `ConfigTransformer.ToConfig()`

- [#268](https://github.com/smartcontractkit/mcms/pull/268) [`d28b0df`](https://github.com/smartcontractkit/mcms/commit/d28b0df6b2dcb9796469dac3387524062c69c383) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - Return the solana.rpc.GetTransactionResult struct as the raw transaction of the Solana SDK.

## 0.6.0

### Minor Changes

- [#256](https://github.com/smartcontractkit/mcms/pull/256) [`45c6a2e`](https://github.com/smartcontractkit/mcms/commit/45c6a2edfa1cd641860dcb3f87c0a32a3bbda636) Thanks [@akhilchainani](https://github.com/akhilchainani)! - Allow callProxy execute capability

- [#245](https://github.com/smartcontractkit/mcms/pull/245) [`7a5944e`](https://github.com/smartcontractkit/mcms/commit/7a5944e1940df6a327ea07eec0c41f0211580133) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - Add context and Converter map TimelockConverter.Convert params

- [#231](https://github.com/smartcontractkit/mcms/pull/231) [`a8447e1`](https://github.com/smartcontractkit/mcms/commit/a8447e1727147fe21ff7f2b8186ceeebeef47a23) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(solana): timelock inspection - operation statuses check

- [#242](https://github.com/smartcontractkit/mcms/pull/242) [`c610826`](https://github.com/smartcontractkit/mcms/commit/c610826d34826e36eabe91e067a6d194398d6564) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - Add TimelockProposal.Convert for solana

- [#238](https://github.com/smartcontractkit/mcms/pull/238) [`abde70c`](https://github.com/smartcontractkit/mcms/commit/abde70ca21a206e6bf452d54e98805d896cd76b5) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(solana): implement get roles for timelock inspection

- [#236](https://github.com/smartcontractkit/mcms/pull/236) [`150a1f6`](https://github.com/smartcontractkit/mcms/commit/150a1f6fac2ec450a377ae5e818f5d196a257a9e) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - Use string for inspector return type

- [#209](https://github.com/smartcontractkit/mcms/pull/209) [`a71dd79`](https://github.com/smartcontractkit/mcms/commit/a71dd79442551bdb757b94263d48b9ef7aa2b3b8) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - Add the `Configurer` component and `SetConfig` call to the Solana SDK.

- [#223](https://github.com/smartcontractkit/mcms/pull/223) [`4adb968`](https://github.com/smartcontractkit/mcms/commit/4adb96870c0a3daac98095656d0fea0753367b0d) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - Add a "context" parameter to all APIs that interact with a blockchain.

- [#227](https://github.com/smartcontractkit/mcms/pull/227) [`21d8809`](https://github.com/smartcontractkit/mcms/commit/21d8809c0a5e8048562804a9c1198367a4eabff1) Thanks [@ecPablo](https://github.com/ecPablo)! - Adds Execute functionality to solana SDK

- [#248](https://github.com/smartcontractkit/mcms/pull/248) [`e153c75`](https://github.com/smartcontractkit/mcms/commit/e153c751aa3f048be66a8687ea5f039c147491d4) Thanks [@ecPablo](https://github.com/ecPablo)! - Timelock execute batch on solana SDK.

- [#211](https://github.com/smartcontractkit/mcms/pull/211) [`be76399`](https://github.com/smartcontractkit/mcms/commit/be76399a414053345b0b6e8e5b1eff951a3efd7e) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - feat(solana): support get opdata, root and root metadata

### Patch Changes

- [#215](https://github.com/smartcontractkit/mcms/pull/215) [`9f39403`](https://github.com/smartcontractkit/mcms/commit/9f394035272baa4f2fcfb33d626486ba113841d7) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - Add the `Executor` component and `SetRoot` call to the Solana SDK.

- [#259](https://github.com/smartcontractkit/mcms/pull/259) [`a4bc13b`](https://github.com/smartcontractkit/mcms/commit/a4bc13b9f8d58fc29f8acb6475929ee757f3588f) Thanks [@anirudhwarrier](https://github.com/anirudhwarrier)! - usbwallet: fix ledger access for latest firmware and add Ledger Flex

- [#225](https://github.com/smartcontractkit/mcms/pull/225) [`7c9cd3d`](https://github.com/smartcontractkit/mcms/commit/7c9cd3d08c4a04cb1dd596b643976a9b96807149) Thanks [@gustavogama-cll](https://github.com/gustavogama-cll)! - Add PDA finders and ContractAddress parser to the Solana SDK

- [#258](https://github.com/smartcontractkit/mcms/pull/258) [`a11a0ee`](https://github.com/smartcontractkit/mcms/commit/a11a0eea5d7321adfabeea0c42131d80a535e0b3) Thanks [@akhilchainani](https://github.com/akhilchainani)! - non-breaking change to allow a salt override to proposals

- [#228](https://github.com/smartcontractkit/mcms/pull/228) [`b953973`](https://github.com/smartcontractkit/mcms/commit/b953973f62b2c2876f55cb050541a3f990cc1ea7) Thanks [@graham-chainlink](https://github.com/graham-chainlink)! - fix(solana): setProgramID on inspection methods

## 0.5.0

### Minor Changes

- [#214](https://github.com/smartcontractkit/mcms/pull/214) [`04cb547`](https://github.com/smartcontractkit/mcms/commit/04cb5474e8ce890566a4e48739a1d917f245c72f) Thanks [@akhilchainani](https://github.com/akhilchainani)! - Add helper function for timelock proposal execution

- [#210](https://github.com/smartcontractkit/mcms/pull/210) [`8431019`](https://github.com/smartcontractkit/mcms/commit/8431019b9a672edf0c257982d677dcf04897c770) Thanks [@akhilchainani](https://github.com/akhilchainani)! - Implement timelock executor interface + EVM implementation

## 0.4.0

### Minor Changes

- [#183](https://github.com/smartcontractkit/mcms/pull/183) [`6dd7030`](https://github.com/smartcontractkit/mcms/commit/6dd7030d76efaa44e75332421c44b1adc1f31728) Thanks [@akhilchainani](https://github.com/akhilchainani)! - Implement EVM Simulations

### Patch Changes

- [#188](https://github.com/smartcontractkit/mcms/pull/188) [`a8db3c4`](https://github.com/smartcontractkit/mcms/commit/a8db3c4ba39d8067bd96fda915544dd17808d599) Thanks [@ecPablo](https://github.com/ecPablo)! - Fix bug in nonce calculation when multiple proposals were executed

## 0.3.0

### Minor Changes

- [#165](https://github.com/smartcontractkit/mcms/pull/165) [`03682a2`](https://github.com/smartcontractkit/mcms/commit/03682a2772b4771f5af05d1ebd49b0a54e30beaf) Thanks [@ecPablo](https://github.com/ecPablo)! - Add SetConfig support for EVM MCMS contract.

## 0.2.0

### Major Changes

- Refactored public API and internal packages to support multiple chain families.
