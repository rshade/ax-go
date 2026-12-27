# Changelog

## [0.11.0](https://github.com/rshade/ax-go/compare/v0.10.0...v0.11.0) (2026-12-27)


### Added

* generate a build-time llms.txt document ([#321](https://github.com/rshade/ax-go/issues/321)) ([7ab4f4f](https://github.com/rshade/ax-go/commit/7ab4f4f079ad0505bc375c705a7ffffd1ffe084e)), refs [#32](https://github.com/rshade/ax-go/issues/32)
* **mcp:** add ExcludeFlag for per-flag MCP exclusion ([1d0fac9](https://github.com/rshade/ax-go/commit/1d0fac9be5b64cee5ab19deb586cffef74af31ab)), refs [#332](https://github.com/rshade/ax-go/issues/332)
* **mcp:** add ExcludeFlag for per-flag MCP exclusion ([#341](https://github.com/rshade/ax-go/issues/341)) ([1d0fac9](https://github.com/rshade/ax-go/commit/1d0fac9be5b64cee5ab19deb586cffef74af31ab))
* **mcp:** preserve command stdout on non-zero exit ([#340](https://github.com/rshade/ax-go/issues/340)) ([daddcef](https://github.com/rshade/ax-go/commit/daddcef65ad9a540c5f0d63fc9bdc5b82acaa9aa)), refs [#333](https://github.com/rshade/ax-go/issues/333)


### Fixed

* **deps:** update dependency @astrojs/starlight to ^0.43.0 ([#336](https://github.com/rshade/ax-go/issues/336)) ([115175e](https://github.com/rshade/ax-go/commit/115175e9b9bd46045a3e3ddfd93d1a55067f391e))
* **deps:** update github.com/tailscale/hujson digest to 8cf2fc3 ([6a05d1f](https://github.com/rshade/ax-go/commit/6a05d1f78fd388e3147b0eb28e1b6abe7bacf923))
* **deps:** update go directive to 1.27.5 ([07bf1d0](https://github.com/rshade/ax-go/commit/07bf1d01bca9877515039cc0ed85a9e104ccd841))
* **deps:** update golang.org/x/perf digest to 331cfee ([011484d](https://github.com/rshade/ax-go/commit/011484d02dd913d79b19ee0bd1ffdf16ebaf6d64))
* **deps:** update golang.org/x/perf digest to 4febdb0 ([#342](https://github.com/rshade/ax-go/issues/342)) ([c9388c4](https://github.com/rshade/ax-go/commit/c9388c4185b19167976d09a9d164e31bbfa33909))
* **deps:** update module github.com/modelcontextprotocol/go-sdk to v1.9.1 ([049a066](https://github.com/rshade/ax-go/commit/049a066ca2d760d58fda002e337cf339af8576d7))
* **deps:** update module go.opentelemetry.io/proto/otlp to v1.12.0 ([f1fba1f](https://github.com/rshade/ax-go/commit/f1fba1f1e42e0259eba94f61d512f0ffbcbbeb61))
* **deps:** update module golang.org/x/tools to v0.53.0 ([#346](https://github.com/rshade/ax-go/issues/346)) ([6828727](https://github.com/rshade/ax-go/commit/682872791b7d2c9c9926eb0f0b7d506750f08536))
* **deps:** update module golang.org/x/tools to v0.54.0 ([1125836](https://github.com/rshade/ax-go/commit/112583657bc2ed59b4850c9c33491df2573ed2e5))
* **deps:** update module google.golang.org/grpc to v1.86.0 ([cb6ecf6](https://github.com/rshade/ax-go/commit/cb6ecf6fe0fc499c8e50d09d4380ebf508cfc748))
* **deps:** update opentelemetry-go monorepo to v1.48.0 ([4ab3013](https://github.com/rshade/ax-go/commit/4ab30138a479b320aa8b4105a1b0e1b6a426ef90))
* **deps:** update opentelemetry-go-contrib monorepo to v0.73.0 ([0f87331](https://github.com/rshade/ax-go/commit/0f87331c61919d77c0cad24930b123bdb9dbd27a))


### Documentation

* **roadmap:** sync with GitHub and adopt release milestones ([#384](https://github.com/rshade/ax-go/issues/384)) ([a76ce52](https://github.com/rshade/ax-go/commit/a76ce52387d963831c2fe058aaf6b212a6ccf958))

## [0.10.0](https://github.com/rshade/ax-go/compare/v0.9.0...v0.10.0) (2026-10-28)


### Added

* **contract:** list the config package's runtime codes in known_codes ([b639b94](https://github.com/rshade/ax-go/commit/b639b943bffe2b4482087e38ec46659c8c6a066a)), closes [#284](https://github.com/rshade/ax-go/issues/284)
* **contract:** register every error code and guard the registry ([a468526](https://github.com/rshade/ax-go/commit/a468526a885e877e4e597bed4f81d59a0e714507)), closes [#285](https://github.com/rshade/ax-go/issues/285)
* **gates:** add slopcheck unread struct-field gate ([991c37a](https://github.com/rshade/ax-go/commit/991c37afbef5faf649919cde31b7eb13badb63d1)), closes [#232](https://github.com/rshade/ax-go/issues/232)


### Fixed

* **deps:** require Go 1.27.2 and golang.org/x/net v0.60.0 ([9cb3bd8](https://github.com/rshade/ax-go/commit/9cb3bd8609bff825ee1c6ec87a2c199ab5160005))
* **deps:** update dependency starlight-links-validator to ^0.27.0 ([4b50059](https://github.com/rshade/ax-go/commit/4b50059ad97cfa20ba28cbd767fab4b037f480d6))
* **deps:** update golang.org/x/perf digest to be2c69f ([a410085](https://github.com/rshade/ax-go/commit/a410085d7df9cbd93458363f0483aec30748f6e6))
* **deps:** update module golang.org/x/tools to v0.51.0 ([7877267](https://github.com/rshade/ax-go/commit/78772676fb11ddbe14feb2694609adfd214b4cf7))
* **deps:** update module golang.org/x/tools to v0.52.0 ([5640fac](https://github.com/rshade/ax-go/commit/5640fac3d83753f99b5c1dba2549af1be89fe2d0))
* **deps:** update module google.golang.org/grpc to v1.85.0 ([e0d5b22](https://github.com/rshade/ax-go/commit/e0d5b224b2988ae14a794910756776f7536d31b1))
* **gates:** close slopcheck false findings raised in PR review ([b209f4f](https://github.com/rshade/ax-go/commit/b209f4fd343da9183abcb3cd3d20e70d051affbd))


### Documentation

* **constitution:** record the llms.txt emit-vs-delegate decision ([#320](https://github.com/rshade/ax-go/issues/320)) ([ec61a1d](https://github.com/rshade/ax-go/commit/ec61a1d48a45e7ddf76ce5befeb0a20c259912b9)), closes [#29](https://github.com/rshade/ax-go/issues/29)
* **roadmap:** sync ROADMAP.md and labels with GitHub state ([2265c91](https://github.com/rshade/ax-go/commit/2265c91be0ee3e403fa6d2a158dac4fbd5e131ff))
* **spec:** add feature specification ([07e0fd7](https://github.com/rshade/ax-go/commit/07e0fd73ec7775a02034c48a8183f1e06bcb1491))
* **spec:** add feature specification ([57cbd5c](https://github.com/rshade/ax-go/commit/57cbd5cc225cf4fa9254b1db37f1fec94a657f6b))
* **spec:** add implementation plan ([e1afb8f](https://github.com/rshade/ax-go/commit/e1afb8f8782ad5bcf523cbe16ce277e0ab165228))
* **spec:** add implementation plan ([5659dcc](https://github.com/rshade/ax-go/commit/5659dccf5d0236e0d991ca87f5b425faff6db69e))
* **spec:** add task breakdown ([acfd419](https://github.com/rshade/ax-go/commit/acfd41986a298e9a0c45be160041c515ed3b5ea5))
* **spec:** add task breakdown ([3bc83d3](https://github.com/rshade/ax-go/commit/3bc83d3c0318bed8a23edf5d9060ee94a5ae4d01))
* **spec:** align spec 032 docs with the shipped audit scope and tests ([906d2b7](https://github.com/rshade/ax-go/commit/906d2b7e8e276e4bfe69de759ed9fc0425e89b22))
* **spec:** complete the spec 032 emit-site survey ([354b0c9](https://github.com/rshade/ax-go/commit/354b0c944ecdafa82e32fae4204fa4e5ea5e3c93))
* **spec:** remediate the spec 033 analysis findings ([e7684b7](https://github.com/rshade/ax-go/commit/e7684b73fca6077d2b954fbeff96620621bb4634))

## [0.9.0](https://github.com/rshade/ax-go/compare/v0.8.0...v0.9.0) (2026-10-08)


### Added

* **ax:** add success warnings and --strict escalation ([8c7eb3b](https://github.com/rshade/ax-go/commit/8c7eb3b859ce65da05efc1ae9c57ae1b111b5c42)), closes [#123](https://github.com/rshade/ax-go/issues/123)
* **mcp:** serve declared prompts, resources and instructions ([8563165](https://github.com/rshade/ax-go/commit/8563165108d51a08e257606d0a0dabc07f38aa9a)), closes [#270](https://github.com/rshade/ax-go/issues/270)
* **schema:** add per-flag enum/example and command capability class to __schema ([#28](https://github.com/rshade/ax-go/issues/28)) ([3af30db](https://github.com/rshade/ax-go/commit/3af30db2bb3cfa0d14b54c7f63a1cceba9a52024))


### Fixed

* **ax:** reset --strict across Execute calls ([4ff59d5](https://github.com/rshade/ax-go/commit/4ff59d540b23dec869040d2e51ef025ea54e48ca)), closes [#123](https://github.com/rshade/ax-go/issues/123)
* **mcp:** bound rendered prompt size and keep list order past one page ([56fe4da](https://github.com/rshade/ax-go/commit/56fe4da6756be14e107586811ce341a0221f63a2))
* **mcp:** dispatch subtree tools/call on the real root ([23fb685](https://github.com/rshade/ax-go/commit/23fb685fc18572895b2a895b7ddb53420660956e)), closes [#237](https://github.com/rshade/ax-go/issues/237)
* **schema:** reject flag examples that --as=mcp cannot carry ([#28](https://github.com/rshade/ax-go/issues/28)) ([3ee5cca](https://github.com/rshade/ax-go/commit/3ee5cca1f299fe3533a3724d0bfc782ce387affa))
* **schema:** reject non-finite floats and validate built-in example types ([#28](https://github.com/rshade/ax-go/issues/28)) ([dd19e20](https://github.com/rshade/ax-go/commit/dd19e208c6166ba3b026dcc35dcd8f2ec39bf012))


### Changed

* **schema:** adapt flag declarations to the 0.8.0 declaration types ([#28](https://github.com/rshade/ax-go/issues/28)) ([4dcd2f3](https://github.com/rshade/ax-go/commit/4dcd2f36dbe456bb3a9e96da05274b4e0f5485e8))
* **schema:** align flag and capability declarations with spec 028 ([#28](https://github.com/rshade/ax-go/issues/28)) ([2938fa3](https://github.com/rshade/ax-go/commit/2938fa375188a415d9fa8e2430b6c5ef3b2b3a91))


### Documentation

* **spec:** add plan for richer per-flag __schema semantics ([#28](https://github.com/rshade/ax-go/issues/28)) ([73cf656](https://github.com/rshade/ax-go/commit/73cf65688947333a6b9c6b639ac5f9e780274ef6))
* **spec:** add tasks for richer per-flag __schema semantics ([#28](https://github.com/rshade/ax-go/issues/28)) ([0274c79](https://github.com/rshade/ax-go/commit/0274c79f03aaa90cb5377e35cca77e0e3e607960))
* **spec:** align richer flag schema declarations with spec 028 contract ([#28](https://github.com/rshade/ax-go/issues/28)) ([1e6215f](https://github.com/rshade/ax-go/commit/1e6215ffc12d77fc3ab2d5d8d8bc4557c2ad3a88))
* **spec:** correct Go version, exit code, and audit path in richer flag schema plan ([#28](https://github.com/rshade/ax-go/issues/28)) ([a047e76](https://github.com/rshade/ax-go/commit/a047e76e68311e0658131efef14d16435f60cb89))
* **spec:** mark spec 028 alignment tasks complete ([#28](https://github.com/rshade/ax-go/issues/28)) ([17bd51a](https://github.com/rshade/ax-go/commit/17bd51a7a92c23e8af6076bdeab334414ee1d3cb))
* **spec:** record actionable_fix in declaration contract and close tasks ([#28](https://github.com/rshade/ax-go/issues/28)) ([56d03da](https://github.com/rshade/ax-go/commit/56d03da1e7b870452655a2f06d6d754809a16516))
* **spec:** resolve analyze findings for richer flag schema ([#28](https://github.com/rshade/ax-go/issues/28)) ([edd8c5a](https://github.com/rshade/ax-go/commit/edd8c5ae7c81cd1367896ef04515d7e08d7bcfa4))
* **spec:** specify serving MCP prompts, resources and instructions ([8afb4b6](https://github.com/rshade/ax-go/commit/8afb4b64ea1c33a15f40e97a07eb4e7aa5b5713b))

## [0.8.0](https://github.com/rshade/ax-go/compare/v0.7.0...v0.8.0) (2026-10-08)


### Added

* **schema:** declare MCP prompts and static resources in __schema ([ba409a0](https://github.com/rshade/ax-go/commit/ba409a0acc4b7252f5a9dc6ec66de8a6b7c569ea)), closes [#138](https://github.com/rshade/ax-go/issues/138)


### Fixed

* **deps:** update golang.org/x/perf digest to 406019b ([c5f49b2](https://github.com/rshade/ax-go/commit/c5f49b20fc7ca6bde42c5ae5838a5718c72cb5e0))
* **deps:** update module go.opentelemetry.io/proto/otlp to v1.11.1 ([ab2679e](https://github.com/rshade/ax-go/commit/ab2679ed0bb9e4ba275b5e96ea20162a1c578b57))
* **deps:** update opentelemetry-go monorepo to v1.47.0 ([9d71e6b](https://github.com/rshade/ax-go/commit/9d71e6bc4c48cd2ca308355c038698feba4154fc))
* **deps:** update opentelemetry-go-contrib monorepo to v0.72.0 ([e4ba6c5](https://github.com/rshade/ax-go/commit/e4ba6c5a6882341f0f38b4d1f2ac4e590f644c92))
* **docs:** show sidebar on docs homepage ([0d2dbbe](https://github.com/rshade/ax-go/commit/0d2dbbec873a0198116216bb105c8d76d3cdb7e4))
* **schema:** close review findings on prompt and resource declarations ([d750d97](https://github.com/rshade/ax-go/commit/d750d97b5a736fcbae21880242ecd1b63a507b50))

## [0.7.0](https://github.com/rshade/ax-go/compare/v0.6.0...v0.7.0) (2026-09-24)


### Added

* **mcp:** skip non-callable commands and add mcp.Exclude ([#254](https://github.com/rshade/ax-go/issues/254)) ([e2571b2](https://github.com/rshade/ax-go/commit/e2571b284f4208f02f8c7047f830dda13daca078)), closes [#253](https://github.com/rshade/ax-go/issues/253)
* **trace:** export ax.MetadataFromContext with live trace IDs ([#220](https://github.com/rshade/ax-go/issues/220)) ([8a88ecf](https://github.com/rshade/ax-go/commit/8a88ecfa8e318b177ee2b162f502f8e655b100de))


### Fixed

* **deps:** update golang.org/x/perf digest to 22c9c6c ([#225](https://github.com/rshade/ax-go/issues/225)) ([23a7dc8](https://github.com/rshade/ax-go/commit/23a7dc851edb632453aa24c69f83caefe4ea487c))
* **execute:** wrap persistent hooks on every command, not just the root ([494729a](https://github.com/rshade/ax-go/commit/494729a52490e93bc7997d50ff6b9918ceb2675b)), closes [#218](https://github.com/rshade/ax-go/issues/218)
* **execute:** wrap persistent hooks on every command, not just the root ([#222](https://github.com/rshade/ax-go/issues/222)) ([494729a](https://github.com/rshade/ax-go/commit/494729a52490e93bc7997d50ff6b9918ceb2675b))


### Documentation

* **roadmap:** sync ROADMAP.md and labels with GitHub state ([d411639](https://github.com/rshade/ax-go/commit/d41163972f086f61c376bb319a995e9573e7d264))
* **roadmap:** sync ROADMAP.md and labels with GitHub state ([#223](https://github.com/rshade/ax-go/issues/223)) ([d411639](https://github.com/rshade/ax-go/commit/d41163972f086f61c376bb319a995e9573e7d264))

## [0.6.0](https://github.com/rshade/ax-go/compare/v0.5.0...v0.6.0) (2026-09-08)


### Added

* **execute:** add WithFlushFunc shutdown callback to Execute ([#213](https://github.com/rshade/ax-go/issues/213)) ([a59a50a](https://github.com/rshade/ax-go/commit/a59a50ac22e7b476f18cd21ee2b9515eb9a764c5)), closes [#119](https://github.com/rshade/ax-go/issues/119)


### Fixed

* **build:** bump go.mod to 1.27.1 to match mise.toml ([#216](https://github.com/rshade/ax-go/issues/216)) ([617f83f](https://github.com/rshade/ax-go/commit/617f83f81c993c1afe277279d01b53ffc73f2f95))
* **deps:** update dependency @astrojs/starlight to ^0.42.0 ([#208](https://github.com/rshade/ax-go/issues/208)) ([1b783eb](https://github.com/rshade/ax-go/commit/1b783eb36aa4b4126075e02d9d7b7fcc3cac7e3b))
* **deps:** update dependency starlight-links-validator to ^0.26.0 ([#209](https://github.com/rshade/ax-go/issues/209)) ([2629551](https://github.com/rshade/ax-go/commit/26295513bd9a371c710ae60861e2848c93ed728d))


### Documentation

* add Go Proverbs audit page and sync roadmap through v0.5.0 ([#217](https://github.com/rshade/ax-go/issues/217)) ([c5a5bd6](https://github.com/rshade/ax-go/commit/c5a5bd6a4a9ca52dec29c5185508ce5b54c1b4e9))

## [0.5.0](https://github.com/rshade/ax-go/compare/v0.4.0...v0.5.0) (2026-08-30)


### ⚠ BREAKING CHANGES

* **guard:** default-on structured audit logging for Guard/Perform ([#196](https://github.com/rshade/ax-go/issues/196))

### Added

* **axtest:** add full-lifecycle command test helper package ([#193](https://github.com/rshade/ax-go/issues/193)) ([8ce718d](https://github.com/rshade/ax-go/commit/8ce718d078d05c152bb5d47c08624f2532ea573d))
* **confirm:** add --yes no-prompt invariant ([#180](https://github.com/rshade/ax-go/issues/180)) ([0656b45](https://github.com/rshade/ax-go/commit/0656b456607c130cb5784510844944d88f0f1f81)), closes [#121](https://github.com/rshade/ax-go/issues/121)
* **guard:** default-on structured audit logging for Guard/Perform ([#196](https://github.com/rshade/ax-go/issues/196)) ([a00d065](https://github.com/rshade/ax-go/commit/a00d065c857264b3b5700a6f90f75bb40408396a)), closes [#179](https://github.com/rshade/ax-go/issues/179)


### Fixed

* **build:** bump Go toolchain to 1.26.7 and pin CI tool versions via … ([#181](https://github.com/rshade/ax-go/issues/181)) ([9131f52](https://github.com/rshade/ax-go/commit/9131f525c4c60f18ffde94a0e6146512b6702fbc))
* **ci:** resolve OTel semconv drift, stale go.sum, and docs lockfile … ([#188](https://github.com/rshade/ax-go/issues/188)) ([7d3995f](https://github.com/rshade/ax-go/commit/7d3995f5057a87b572aa2cd69d2c2b8f3d49bb92))
* **deps:** update github.com/tailscale/hujson digest to b80ff77 ([#152](https://github.com/rshade/ax-go/issues/152)) ([763ba39](https://github.com/rshade/ax-go/commit/763ba394866980f5d8b257a2499555095a8f148b))
* **deps:** update golang.org/x/perf digest to 19be9d8 ([#184](https://github.com/rshade/ax-go/issues/184)) ([ff89d45](https://github.com/rshade/ax-go/commit/ff89d45f5e060f5dedb27b8aef92899a8b51ca35))
* **deps:** update golang.org/x/perf digest to ebcb479 ([#172](https://github.com/rshade/ax-go/issues/172)) ([3f805a1](https://github.com/rshade/ax-go/commit/3f805a19ae87a602145f15a1ef157f55a5680868))
* **deps:** update module github.com/modelcontextprotocol/go-sdk to v1.7.0 ([#155](https://github.com/rshade/ax-go/issues/155)) ([998bdd8](https://github.com/rshade/ax-go/commit/998bdd83b8eef2b448ea854174c759462f5f95ab))
* **deps:** update module go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc to v0.70.0 ([#162](https://github.com/rshade/ax-go/issues/162)) ([306a300](https://github.com/rshade/ax-go/commit/306a30009269de3025d5f8cb90185c6694259ea8))
* **deps:** update module google.golang.org/grpc to v1.83.0 ([#157](https://github.com/rshade/ax-go/issues/157)) ([021a3f6](https://github.com/rshade/ax-go/commit/021a3f6927d7b99dd2f2cc4808f25ada347e0858))
* **deps:** update module google.golang.org/grpc to v1.83.1 ([#176](https://github.com/rshade/ax-go/issues/176)) ([79f1dfe](https://github.com/rshade/ax-go/commit/79f1dfed8e1ee6492930a04e9f2da1b0b2926bc3))
* **deps:** update module google.golang.org/grpc to v1.83.2 ([#187](https://github.com/rshade/ax-go/issues/187)) ([369f1d3](https://github.com/rshade/ax-go/commit/369f1d341d0c3823f6cde3ad29e32cc145a258d0))
* **deps:** update module google.golang.org/protobuf to v1.36.12 ([#169](https://github.com/rshade/ax-go/issues/169)) ([5e67941](https://github.com/rshade/ax-go/commit/5e67941d9270a2ee9ef3e30bf3d11711ddd62388))
* **deps:** update opentelemetry-go monorepo to v1.45.0 ([#161](https://github.com/rshade/ax-go/issues/161)) ([1bbfce3](https://github.com/rshade/ax-go/commit/1bbfce3e4f87359738b891c0fb839eea1619289a))
* **deps:** update opentelemetry-go monorepo to v1.46.0 ([#192](https://github.com/rshade/ax-go/issues/192)) ([538d70d](https://github.com/rshade/ax-go/commit/538d70da2f6bb65d319c96d051660d8e8655cd75))
* **deps:** update opentelemetry-go-contrib monorepo to v0.71.0 ([#195](https://github.com/rshade/ax-go/issues/195)) ([5033edd](https://github.com/rshade/ax-go/commit/5033eddc5c74679dbd458b3c053f9dfa648333ee))
* unblock v0.5.0 release CI and harden coverage gate ([#198](https://github.com/rshade/ax-go/issues/198)) ([dfa9b8e](https://github.com/rshade/ax-go/commit/dfa9b8e1933dd6498b6e7788b54ddf8b611ebcd0)), closes [#120](https://github.com/rshade/ax-go/issues/120) [#69](https://github.com/rshade/ax-go/issues/69)

## [0.4.0](https://github.com/rshade/ax-go/compare/v0.3.0...v0.4.0) (2026-07-24)


### Added

* **ci:** enforce performance regression budget in CI ([#107](https://github.com/rshade/ax-go/issues/107)) ([77af8f4](https://github.com/rshade/ax-go/commit/77af8f44b2f19cb2a171d7a59b396d8917cae0e9)), closes [#22](https://github.com/rshade/ax-go/issues/22)
* **logging:** add import-isolated logging package over internal/logcore ([#151](https://github.com/rshade/ax-go/issues/151)) ([93dd453](https://github.com/rshade/ax-go/commit/93dd4531b4db72df2e282ff3a6b7003f35617f35)), closes [#144](https://github.com/rshade/ax-go/issues/144)
* **schema:** enumerate non-deterministic fields per command output ([808b612](https://github.com/rshade/ax-go/commit/808b612580285fde15e1229b72952cf65ba1140b)), closes [#16](https://github.com/rshade/ax-go/issues/16)
* **schema:** enumerate non-deterministic fields per command output ([#146](https://github.com/rshade/ax-go/issues/146)) ([808b612](https://github.com/rshade/ax-go/commit/808b612580285fde15e1229b72952cf65ba1140b))
* **surfacecheck:** gate the root public API surface against a reviewed baseline ([#148](https://github.com/rshade/ax-go/issues/148)) ([99eda4a](https://github.com/rshade/ax-go/commit/99eda4a53b0786b90bc59bd5d1fe34b08a58b913)), closes [#18](https://github.com/rshade/ax-go/issues/18)
* **telemetry:** make OTLP export and gRPC dial independently opt-out… ([#150](https://github.com/rshade/ax-go/issues/150)) ([6e8f38a](https://github.com/rshade/ax-go/commit/6e8f38ac47f09c5c1dd9053cd7bac7b6520158c2))


### Fixed

* **deps:** update github.com/tailscale/hujson digest to 10d7940 ([#116](https://github.com/rshade/ax-go/issues/116)) ([6883ed3](https://github.com/rshade/ax-go/commit/6883ed3b257babc744e64f8aa58b430a0831f784))
* **deps:** update github.com/tailscale/hujson digest to 78b5b16 ([#141](https://github.com/rshade/ax-go/issues/141)) ([62b4beb](https://github.com/rshade/ax-go/commit/62b4beb0dc051cbf8cb486bfc906c0b0d075c08b))
* **deps:** update golang.org/x/perf digest to 82a0b07 ([#108](https://github.com/rshade/ax-go/issues/108)) ([0a9aab0](https://github.com/rshade/ax-go/commit/0a9aab05f8a1e319b9e55f16fa10e193aa402fec))
* **deps:** update module go.opentelemetry.io/proto/otlp to v1.11.0 ([#147](https://github.com/rshade/ax-go/issues/147)) ([d53e4f7](https://github.com/rshade/ax-go/commit/d53e4f7cbeb2370a14e6671d27c0dda8a09fd590))
* **deps:** update module google.golang.org/grpc to v1.82.0 ([#97](https://github.com/rshade/ax-go/issues/97)) ([b6744c8](https://github.com/rshade/ax-go/commit/b6744c8f95e4044fb0c0c9dda75e0cf78325c091))
* **deps:** update module google.golang.org/grpc to v1.82.1 ([#114](https://github.com/rshade/ax-go/issues/114)) ([6658ce8](https://github.com/rshade/ax-go/commit/6658ce80c37fd0f2cb26d3b4cdd7bb8e2b70821d))
* kimi evaluation fixes ([#117](https://github.com/rshade/ax-go/issues/117)) ([60fa703](https://github.com/rshade/ax-go/commit/60fa703238ad46da23fe24887f1863e598299b44))


### Documentation

* add Diátaxis tutorial, how-to, and explanation pages ([#98](https://github.com/rshade/ax-go/issues/98)) ([5bf703a](https://github.com/rshade/ax-go/commit/5bf703a7c8bf040ad3bdf60e05544b860cd35642))
* add SECURITY.md vulnerability disclosure policy ([fc8f87d](https://github.com/rshade/ax-go/commit/fc8f87d3078a3641a34c7b4c04d6f3d9ce55cbf6)), closes [#19](https://github.com/rshade/ax-go/issues/19)
* **contract:** document that import-isolated packages carry no live … ([#149](https://github.com/rshade/ax-go/issues/149)) ([31b1ea5](https://github.com/rshade/ax-go/commit/31b1ea58809762a6df243ba5829cd78b515c4a5e)), closes [#145](https://github.com/rshade/ax-go/issues/145)

## [0.3.0](https://github.com/rshade/ax-go/compare/v0.2.0...v0.3.0) (2026-06-30)


### Added

* **ax:** add Guard and Perform dry-run side-effect guards ([#93](https://github.com/rshade/ax-go/issues/93)) ([a6f09c7](https://github.com/rshade/ax-go/commit/a6f09c7e0805a9e9d4f0b7d65d9aa52aaf400549)), closes [#13](https://github.com/rshade/ax-go/issues/13)
* **ci:** enforce per-package and repo-wide coverage floors ([#80](https://github.com/rshade/ax-go/issues/80)) ([7b09049](https://github.com/rshade/ax-go/commit/7b09049d652b3b7201cc122041a332a2f9fc2e30)), closes [#21](https://github.com/rshade/ax-go/issues/21)
* **error:** add retryable and retry_after_seconds recovery fields to… ([#95](https://github.com/rshade/ax-go/issues/95)) ([e707c68](https://github.com/rshade/ax-go/commit/e707c684e445fbe39fe84145c056a3ec0a767216))
* **mcp:** run any ax-go CLI as a live MCP server ([#89](https://github.com/rshade/ax-go/issues/89)) ([85bfc13](https://github.com/rshade/ax-go/commit/85bfc139bdc7c6a08eaa59acefbef92d905c2bff))


### Fixed

* **deps:** update astro monorepo ([#85](https://github.com/rshade/ax-go/issues/85)) ([d7fca4b](https://github.com/rshade/ax-go/commit/d7fca4bb307c34f1daf4e7107fc762a957a2b208))
* **deps:** update dependency @astrojs/starlight to ^0.41.0 ([#86](https://github.com/rshade/ax-go/issues/86)) ([7231fab](https://github.com/rshade/ax-go/commit/7231fab619459ddebfd8d752cddefbf7212cd35a))


### Documentation

* **readme:** add compatibility matrix and CONTRIBUTING guide ([9fab58f](https://github.com/rshade/ax-go/commit/9fab58f1f78deeb810536670c201c98bb5c01dcd)), closes [#23](https://github.com/rshade/ax-go/issues/23)

## [0.2.0](https://github.com/rshade/ax-go/compare/v0.1.0...v0.2.0) (2026-06-21)


### Added

* add import-isolated public contract packages for thin consumers ([#79](https://github.com/rshade/ax-go/issues/79)) ([05f0536](https://github.com/rshade/ax-go/commit/05f053618f385c716ffead6309c7b1b26665e3d9)), closes [#78](https://github.com/rshade/ax-go/issues/78)


### Fixed

* **deps:** update dependency sharp to ^0.35.0 ([#74](https://github.com/rshade/ax-go/issues/74)) ([4ed45b7](https://github.com/rshade/ax-go/commit/4ed45b77bb2c5d998562c019ca222bc9bdb3f9fd))


### Documentation

* bumping version ([15051a4](https://github.com/rshade/ax-go/commit/15051a47c5c13ba22ff4f9de022a33b9089b621e))
* **site:** scaffold Astro Starlight docs site consuming rshade-theme ([#72](https://github.com/rshade/ax-go/issues/72)) ([30d78b3](https://github.com/rshade/ax-go/commit/30d78b39d41812b9ddefdd4db7e4d012981a9ff3)), closes [#68](https://github.com/rshade/ax-go/issues/68)

## [0.1.0](https://github.com/rshade/ax-go/compare/v0.0.2...v0.1.0) (2026-06-19)


### Added

* **loki:** add opt-in Loki direct-push addon with cardinality ([#60](https://github.com/rshade/ax-go/issues/60)) ([0652f76](https://github.com/rshade/ax-go/commit/0652f76ea983cdc94e366b9832474e884e8ff609))


### Changed

* **telemetry:** dedupe sanitizer + mutex writer, simplify fail-open helpers ([#51](https://github.com/rshade/ax-go/issues/51)) ([238d425](https://github.com/rshade/ax-go/commit/238d425e4b88c745880d80d6fbc74351411f58f1)), closes [#45](https://github.com/rshade/ax-go/issues/45) [#46](https://github.com/rshade/ax-go/issues/46) [#47](https://github.com/rshade/ax-go/issues/47) [#48](https://github.com/rshade/ax-go/issues/48)


### Documentation

* **governance:** add stability & deprecation policy as constitution Principles XI–XII ([#61](https://github.com/rshade/ax-go/issues/61)) ([aa50d76](https://github.com/rshade/ax-go/commit/aa50d76187c9029d774b3cd8b4e72d8a8870d519)), closes [#17](https://github.com/rshade/ax-go/issues/17)

## [0.0.2](https://github.com/rshade/ax-go/compare/v0.0.1...v0.0.2) (2026-06-13)


### Added

* **config:** add Hujson patch API and freeze v0.1.0 output contracts ([#37](https://github.com/rshade/ax-go/issues/37)) ([43187ad](https://github.com/rshade/ax-go/commit/43187adef95de52a58e6cf805fae481d763305f3)), closes [#3](https://github.com/rshade/ax-go/issues/3) [#6](https://github.com/rshade/ax-go/issues/6) [#14](https://github.com/rshade/ax-go/issues/14)
* **telemetry:** add real OTLP export and command span lifecycle ([#49](https://github.com/rshade/ax-go/issues/49)) ([c28f86a](https://github.com/rshade/ax-go/commit/c28f86a9893a8d3b52e88eb28ced99a3af9e6b3b)), closes [#2](https://github.com/rshade/ax-go/issues/2)

## 0.0.1 (2026-06-11)


### Added

* **ax:** bootstrap the Agentic Experience foundation for Go CLIs ([4b2b85f](https://github.com/rshade/ax-go/commit/4b2b85fe347adf2d68c606b6a3a21c723ca9b50f))
* **config:** bound config reads at the read boundary (1 MiB cap) ([d9c2950](https://github.com/rshade/ax-go/commit/d9c29507fae6fce0223ed098b46bde7c9179a858))
* **config:** bound config reads at the read boundary (1 MiB cap) ([ea74c7d](https://github.com/rshade/ax-go/commit/ea74c7de4c66b642c5251b627c9e178fbe5c3380)), closes [#1](https://github.com/rshade/ax-go/issues/1)
* **version:** inject build-time version via -ldflags ([de97321](https://github.com/rshade/ax-go/commit/de9732168d960d77edc645ec3faa868c4e1d2165))
* **version:** inject build-time version via -ldflags ([dd42c87](https://github.com/rshade/ax-go/commit/dd42c872b3a2555ff260752c9fd0d5b4415371a0)), closes [#6](https://github.com/rshade/ax-go/issues/6)


### Documentation

* **constitution:** amend Principle VII for documentation-as-contract (v1.1.0) ([5e09602](https://github.com/rshade/ax-go/commit/5e09602becc96c0ae38c81347140546f439ba1ea))
* **constitution:** ratify v1.0.0 and wire ADR-to-spec retirement ([4d836dc](https://github.com/rshade/ax-go/commit/4d836dc261e503337f9b3e7829944b04c9476f29))
