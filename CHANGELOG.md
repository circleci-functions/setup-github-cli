# Changelog

All notable changes to setup-github-cli will be documented in this file. Each release's section is added
by its release PR (see [RELEASE.md](RELEASE.md)) and becomes its GitHub release notes.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.4.0] - 2026-12-11

### What's Changed
* Stop passing a GitHub token to CI to download the toolkit by @stiyyagura0901 in https://github.com/circleci-functions/setup-github-cli/pull/27
* Say to use setup-github-cli instead of the circleci/github-cli orb by @mangyau in https://github.com/circleci-functions/setup-github-cli/pull/33
* Publish a pre-release from a branch with a pipeline parameter by @stiyyagura0901 in https://github.com/circleci-functions/setup-github-cli/pull/34
* Fix the README by @stiyyagura0901 in https://github.com/circleci-functions/setup-github-cli/pull/37
* Add version and path step outputs by @mangyau in https://github.com/circleci-functions/setup-github-cli/pull/39


**Full Changelog**: https://github.com/circleci-functions/setup-github-cli/compare/v0.3.0...v0.4.0

## [0.3.0] - 2026-10-22

### What's Changed
* Update module golang.org/x/text to v0.41.0 [SECURITY] by @renovate[bot] in https://github.com/circleci-functions/setup-github-cli/pull/12
* Update toolkit to v0.3.0 by @stiyyagura0901 in https://github.com/circleci-functions/setup-github-cli/pull/24
* Verify the gh archive and keep --token out of errors by @stiyyagura0901 in https://github.com/circleci-functions/setup-github-cli/pull/21
* Require a full version and make sure the installed gh wins on PATH by @stiyyagura0901 in https://github.com/circleci-functions/setup-github-cli/pull/22
* Lead the README with the functions block and fill its gaps by @stiyyagura0901 in https://github.com/circleci-functions/setup-github-cli/pull/23
* Fix TestConfigureTokenQuoting for Token-based ConfigureOptions by @stiyyagura0901 in https://github.com/circleci-functions/setup-github-cli/pull/26

### New Contributors
* @renovate[bot] made their first contribution in https://github.com/circleci-functions/setup-github-cli/pull/12

**Full Changelog**: https://github.com/circleci-functions/setup-github-cli/compare/v0.2.0...v0.3.0

## [0.2.0] - 2026-10-13

### What's Changed
* Release by merging a release PR by @stiyyagura0901 in https://github.com/circleci-functions/setup-github-cli/pull/9
* Set the code owner team by @stiyyagura0901 in https://github.com/circleci-functions/setup-github-cli/pull/11


**Full Changelog**: https://github.com/circleci-functions/setup-github-cli/compare/v0.1.0...v0.2.0

## [0.1.0] - 2026-10-07

The last release made by pushing a tag, published as `v0.1.0-023a029`. Earlier releases are in
the repo's [tags](https://github.com/circleci-functions/setup-github-cli/tags).
