# Changelog

## [1.15.0](https://github.com/egmacke/stk/compare/v1.14.0...v1.15.0) (2026-12-02)


### Features

* restack only the current stack on sync and restack, with --all for every stack ([#49](https://github.com/egmacke/stk/issues/49)) ([8912a4a](https://github.com/egmacke/stk/commit/8912a4acf6d7bf5c1ed8fe9b78c850a55ac16639))

## [1.14.0](https://github.com/egmacke/stk/compare/v1.13.0...v1.14.0) (2026-11-04)


### Features

* detach HEAD when sync steps off a branch onto one held by another worktree ([#47](https://github.com/egmacke/stk/issues/47)) ([dc132f9](https://github.com/egmacke/stk/commit/dc132f98b65b590c1ce960f2bd25a4ac0a554a4f))

## [1.13.0](https://github.com/egmacke/stk/compare/v1.12.1...v1.13.0) (2026-10-26)


### Features

* undo the sync's restack when uncommitted changes would not go back cleanly ([#45](https://github.com/egmacke/stk/issues/45)) ([5e1e110](https://github.com/egmacke/stk/commit/5e1e110d9aefeccdca5d75f7917ded44c06e1dc0))

## [1.12.1](https://github.com/egmacke/stk/compare/v1.12.0...v1.12.1) (2026-10-26)


### Bug fixes

* keep merged pull requests in GitHub stacks, as gh stack does ([#43](https://github.com/egmacke/stk/issues/43)) ([7083117](https://github.com/egmacke/stk/commit/7083117b65ba99779ad0db8fbefe8eccc02fd659))

## [1.12.0](https://github.com/egmacke/stk/compare/v1.11.0...v1.12.0) (2026-10-20)


### Features

* keep stk sync and stk restack to the current worktree, with --all-worktrees to opt out ([#41](https://github.com/egmacke/stk/issues/41)) ([4f0a564](https://github.com/egmacke/stk/commit/4f0a56401acdf179a5fe533574bfc047056565bf))

## [1.11.0](https://github.com/egmacke/stk/compare/v1.10.0...v1.11.0) (2026-10-20)


### Features

* pull changes made to linked stacks on GitHub into stk sync ([#39](https://github.com/egmacke/stk/issues/39)) ([36d6a23](https://github.com/egmacke/stk/commit/36d6a23378358a1f238db8780e6198c5c09838f7))

## [1.10.0](https://github.com/egmacke/stk/compare/v1.9.1...v1.10.0) (2026-10-19)


### Features

* bold the picker's selection and jump to the best match while filtering ([#37](https://github.com/egmacke/stk/issues/37)) ([72d516c](https://github.com/egmacke/stk/commit/72d516ceddc3085145c28cd5eef966a137fcbe1f))
* warn about stacks a restack had to leave behind ([#36](https://github.com/egmacke/stk/issues/36)) ([83a54cf](https://github.com/egmacke/stk/commit/83a54cfab3349ea814a9c73d374b8c0763b99e09))

## [1.9.1](https://github.com/egmacke/stk/compare/v1.9.0...v1.9.1) (2026-10-14)


### Bug fixes

* keep commits already on trunk out of generated pull request bodies ([#34](https://github.com/egmacke/stk/issues/34)) ([b71326d](https://github.com/egmacke/stk/commit/b71326dd972f8e8643c6272fccfa8fbe775d42b2))

## [1.9.0](https://github.com/egmacke/stk/compare/v1.8.0...v1.9.0) (2026-09-29)


### Features

* negotiate shared commits and refresh trunk before pushing a new branch ([#32](https://github.com/egmacke/stk/issues/32)) ([beeb575](https://github.com/egmacke/stk/commit/beeb575a10f032848a8776a6065bdcdfdfa8c24c))

## [1.8.0](https://github.com/egmacke/stk/compare/v1.7.0...v1.8.0) (2026-09-28)


### Features

* keep sync and restack going past conflicts on other stacks ([#30](https://github.com/egmacke/stk/issues/30)) ([45bfddf](https://github.com/egmacke/stk/commit/45bfddf789745bc6ef207c00ece7245163623180))

## [1.7.0](https://github.com/egmacke/stk/compare/v1.6.0...v1.7.0) (2026-09-23)


### Features

* triage untracked branches, tracking or deleting each one ([#28](https://github.com/egmacke/stk/issues/28)) ([ab27e19](https://github.com/egmacke/stk/commit/ab27e1940096b62963c528c051a7df86a826f2d2))

## [1.6.0](https://github.com/egmacke/stk/compare/v1.5.0...v1.6.0) (2026-09-23)


### Features

* choose where a generated pull request title comes from ([#26](https://github.com/egmacke/stk/issues/26)) ([b7f0ba3](https://github.com/egmacke/stk/commit/b7f0ba338bb3929d3857b8bacb95d8b79c3fbb47))

## [1.5.0](https://github.com/egmacke/stk/compare/v1.4.0...v1.5.0) (2026-09-23)


### Features

* track an untracked branch onto trunk on checkout ([#23](https://github.com/egmacke/stk/issues/23)) ([cad4f35](https://github.com/egmacke/stk/commit/cad4f35b98d5cf780093a5ebcdc0d4cc34b00911))

## [1.4.0](https://github.com/egmacke/stk/compare/v1.3.0...v1.4.0) (2026-09-22)


### Features

* force a submit past the declined lease ([#21](https://github.com/egmacke/stk/issues/21)) ([dda7e0d](https://github.com/egmacke/stk/commit/dda7e0d1cb1712f841e8c5c880f02447fa3e6f91))

## [1.3.0](https://github.com/egmacke/stk/compare/v1.2.0...v1.3.0) (2026-09-16)


### Features

* offer an upgrade when a newer release is published ([#19](https://github.com/egmacke/stk/issues/19)) ([be7ba0e](https://github.com/egmacke/stk/commit/be7ba0ec73c11ce1b4aa757122a5aff18605b220))

## [1.2.0](https://github.com/egmacke/stk/compare/v1.1.0...v1.2.0) (2026-09-16)


### Features

* settle the stack on GitHub from stk sync ([#17](https://github.com/egmacke/stk/issues/17)) ([05d7c3d](https://github.com/egmacke/stk/commit/05d7c3da913a205fd065e0da3dde614107651da7))

## [1.1.0](https://github.com/egmacke/stk/compare/v1.0.0...v1.1.0) (2026-09-14)


### Features

* add a release process with verified installs and self-update ([#12](https://github.com/egmacke/stk/issues/12)) ([b92547d](https://github.com/egmacke/stk/commit/b92547d26f70a1bbfe70f5e59edd7d573610869e))
* **ui:** open the picker on the current branch, and colour the CLI ([#11](https://github.com/egmacke/stk/issues/11)) ([6bc88d9](https://github.com/egmacke/stk/commit/6bc88d98aa1079689ca68b5d82d4d35b084965b7))

## 1.0.0 (2026-09-14)


### Features

* add a release process with verified installs and self-update ([#12](https://github.com/egmacke/stk/issues/12)) ([b92547d](https://github.com/egmacke/stk/commit/b92547d26f70a1bbfe70f5e59edd7d573610869e))
* **ui:** open the picker on the current branch, and colour the CLI ([#11](https://github.com/egmacke/stk/issues/11)) ([6bc88d9](https://github.com/egmacke/stk/commit/6bc88d98aa1079689ca68b5d82d4d35b084965b7))
