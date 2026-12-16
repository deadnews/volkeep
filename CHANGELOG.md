# Changelog

## [0.2.5](https://github.com/deadnews/volkeep/compare/v0.2.4...v0.2.5) - 2026-12-16

### Bug fixes

- _(discover)_ prefer running containers when claiming shared volumes - ([e2f419c](https://github.com/deadnews/volkeep/commit/e2f419c7c42e49726d4e4204bef11fe1ffdb8a8e))

### Refactor

- _(dockerx)_ migrate from `docker/docker` to `moby/moby/client` - ([afead7a](https://github.com/deadnews/volkeep/commit/afead7acef3a0570707f7802680656267f711bf5))

### Chores

- _(goreleaser)_ drop the changelog from release notes - ([31d8daa](https://github.com/deadnews/volkeep/commit/31d8daaedbd5618fab0b1ea57a3dd1d681d9b83e))
- _(make)_ run `govulncheck` after updating deps - ([037a3be](https://github.com/deadnews/volkeep/commit/037a3be810fb2d6414b3f0ce85a6b180854b3d70))
- set `restart: no` on dev services - ([f2dc1ef](https://github.com/deadnews/volkeep/commit/f2dc1efcd37531c17041ec3d4a755eab867134ab))

## [0.2.4](https://github.com/deadnews/volkeep/compare/v0.2.3...v0.2.4) - 2026-11-16

### Bug fixes

- _(daemon)_ fold jitter into the scheduled fire time - ([f5172c6](https://github.com/deadnews/volkeep/commit/f5172c6cd0fb8af243f6a4b734949de4f4dc8409))
- _(daemon)_ spare volumes of invalid containers in the sweep - ([bf8d892](https://github.com/deadnews/volkeep/commit/bf8d8927634619953f3dce1f7f27567495da4b8a))

### Refactor

- _(daemon)_ drop failure framing from repo init errors - ([a243b74](https://github.com/deadnews/volkeep/commit/a243b74eec34e182c974d4f1160f2deddc4d5440))
- _(daemon)_ use `time.After` for the schedule timer - ([ff2bdae](https://github.com/deadnews/volkeep/commit/ff2bdae99a579cc812743f59e9b337b84852bb69))
- _(daemon)_ take the trigger channel in `Run`, drop `Trigger` - ([843fee8](https://github.com/deadnews/volkeep/commit/843fee8ef0ae1ed592379804080773da23952f56))

### Testing

- reuse `captureLogs` for log assertions - ([70a7e26](https://github.com/deadnews/volkeep/commit/70a7e2600efab6b102cc7cb10793e83db44c77a8))

### Styling

- break long lines - ([06bcbdc](https://github.com/deadnews/volkeep/commit/06bcbdcd4bf0c6c79c2afb74388161f6e851ff08))

### Chores

- _(prek)_ build `golangci-lint` with a prek-managed go - ([03128d3](https://github.com/deadnews/volkeep/commit/03128d3189a7248cd81ff250096024a0e6f555f0))

## [0.2.3](https://github.com/deadnews/volkeep/compare/v0.2.2...v0.2.3) - 2026-10-14

### Bug fixes

- _(daemon)_ spare discovered volumes in the sweep - ([a4b7c4a](https://github.com/deadnews/volkeep/commit/a4b7c4aa0c11c3ea006153cad829f2de492884b0))
- _(daemon)_ drop `error=<nil>` from exec failure logs - ([7cc344a](https://github.com/deadnews/volkeep/commit/7cc344a2d81b54fc7cc2f5125441fc7888adac9a))
- _(discover)_ let a hooked container claim a shared volume first - ([fb7bc37](https://github.com/deadnews/volkeep/commit/fb7bc37bccbe2ba1919207a647b8c8ebbb183130))
- _(restic)_ expire snapshots of any host or path in the sweep - ([b229afc](https://github.com/deadnews/volkeep/commit/b229afc88d20552da64ca404cdb35e5718ae6835))

### Documentation

- _(readme)_ rewrite restore section - ([f29cc89](https://github.com/deadnews/volkeep/commit/f29cc8912a3155c80686b7fbefc87979daf3153b))
- _(readme)_ link the grafana dashboard - ([c478064](https://github.com/deadnews/volkeep/commit/c47806408597009d81af6879863c72eab56b6e11))

### Performance

- _(restic)_ pick each volume's own snapshot as backup parent - ([d9e06f2](https://github.com/deadnews/volkeep/commit/d9e06f2ddc3dbdd160444d8509cedd90dfbf9fbf))

### Chores

- _(make)_ default `tag` to bumped version - ([3c2cf10](https://github.com/deadnews/volkeep/commit/3c2cf1005d051a900ed0672352b7202fc0e80ac2))

## [0.2.2](https://github.com/deadnews/volkeep/compare/v0.2.1...v0.2.2) - 2026-08-22

### Dependencies

- update to `go:1.27` - ([11c3caf](https://github.com/deadnews/volkeep/commit/11c3caf46e598b354511b7d3ef548f78a9d81f33))

## [0.2.1](https://github.com/deadnews/volkeep/compare/v0.2.0...v0.2.1) - 2026-08-06

### Bug fixes

- _(daemon)_ drop `error=<nil>` from restic failure logs - ([33ec3fa](https://github.com/deadnews/volkeep/commit/33ec3fa863dff1255911820feb26814318b5da48))
- _(daemon)_ stop counting cancelled volumes as failed - ([5c266dd](https://github.com/deadnews/volkeep/commit/5c266dd429810b74937493dc93bc48e2e355a75d))
- _(discover)_ warn when a shared volume loses its `exec` or `stop` - ([631d464](https://github.com/deadnews/volkeep/commit/631d46423a98cedb695dfb3e20a2cc6205095620))

### Refactor

- _(label)_ make the label contract explicit - ([28ba658](https://github.com/deadnews/volkeep/commit/28ba658b7e9412e40ae62ef7645a48a9d24e976f))
- drop dead `Volume` type - ([44fa9e6](https://github.com/deadnews/volkeep/commit/44fa9e654dd7b9be6021463c7f4ba328b8837d37))

### Performance

- _(daemon)_ keep `restic` cache in a shared `volkeep-cache` volume - ([7ca84e5](https://github.com/deadnews/volkeep/commit/7ca84e594e1937f000a26ba46eae64f63b0b135a))

### Chores

- _(docker)_ run as a numeric uid - ([5879e23](https://github.com/deadnews/volkeep/commit/5879e233b96b0578a17c8345649108cef916c080))
- _(make)_ add `alpha` target for pre-release tags - ([d120767](https://github.com/deadnews/volkeep/commit/d12076714f7aca21e878199594354811b3603ddf))

## [0.2.0](https://github.com/deadnews/volkeep/compare/v0.1.0...v0.2.0) - 2026-07-22

### Features

- forward `RESTIC_*` env to workers ([#10](https://github.com/deadnews/volkeep/issues/10)) - ([65476cb](https://github.com/deadnews/volkeep/commit/65476cbee42bd8b268c3e2e038486c8e9c24aa7b))

### Bug fixes

- self-healing repo locks, structured backup metrics ([#9](https://github.com/deadnews/volkeep/issues/9)) - ([0d7356e](https://github.com/deadnews/volkeep/commit/0d7356e9f3ad7f88174739107ba13dcd0d2d3d8c))

## [0.1.0](https://github.com/deadnews/volkeep/compare/v0.0.4...v0.1.0) - 2026-07-06

### Features

- add `volkeep.exec-pre` pre-backup command ([#8](https://github.com/deadnews/volkeep/issues/8)) - ([9d8fe3f](https://github.com/deadnews/volkeep/commit/9d8fe3f8e7f613c62bc330b59e3fcad04282aafe))

## [0.0.4](https://github.com/deadnews/volkeep/compare/v0.0.3...v0.0.4) - 2026-06-23

### Bug fixes

- _(dockerx)_ restrict worker caps to `DAC_READ_SEARCH` ([#5](https://github.com/deadnews/volkeep/issues/5)) - ([4962d59](https://github.com/deadnews/volkeep/commit/4962d59ea21dc981f30fe6de96c14f9869b9bb7d))

## [0.0.3](https://github.com/deadnews/volkeep/compare/v0.0.2...v0.0.3) - 2026-06-10

### Bug fixes

- prune once per pass, not per volume ([#4](https://github.com/deadnews/volkeep/issues/4)) - ([09516d6](https://github.com/deadnews/volkeep/commit/09516d6a33790697b90a8f99fd15592d346accc3))

## [0.0.2](https://github.com/deadnews/volkeep/compare/v0.0.1...v0.0.2) - 2026-06-07

### Bug fixes

- skip docker anonymous volumes - ([0d7b457](https://github.com/deadnews/volkeep/commit/0d7b4576db7f6ecd608b7cf630251beab4b3693b))

## [0.0.1](https://github.com/deadnews/volkeep/commits/v0.0.1) - 2026-06-06

### Features

- select local repo via `RESTIC_REPOSITORY=volume:` scheme ([#2](https://github.com/deadnews/volkeep/issues/2)) - ([ac03907](https://github.com/deadnews/volkeep/commit/ac039072d8dd50d7c10a4130aadceaf6d5ecae49))
- init - ([c527187](https://github.com/deadnews/volkeep/commit/c5271872906691832633864f95fb4806e7e7957e))

<!-- generated by git-cliff -->
