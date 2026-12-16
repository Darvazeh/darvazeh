# Governance

Darvazeh is a small volunteer project. Decisions are made in the open, in issues and pull requests.

## Maintainers

| Name | GitHub | Area |
|---|---|---|
| Arya Sadeghy | @aryasadeghy | everything (lead) |

Maintainers review and merge pull requests, cut releases, and moderate under the
[Code of Conduct](CODE_OF_CONDUCT.md). Someone who has made several good contributions to one area
(an app, the core, translations) can be invited as a maintainer for that area.

## How decisions are made

- Day-to-day changes: one maintainer's approval on the pull request.
- Bigger changes (a new platform, a change to the [local API](docs/api.md), anything touching user privacy):
  open an issue first so people can comment for at least a few days. The lead maintainer decides if there is
  no agreement.

## Releases

One version number covers every app. Releases are cut by merging the release pull request that
[release-please](https://github.com/googleapis/release-please) keeps up to date (see CONTRIBUTING.md).
