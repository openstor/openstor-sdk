# OpenStor SDK maintainer notes

These notes apply to [openstor/openstor-sdk](https://github.com/openstor/openstor-sdk). The SDK is an internal library consumed only by OpenStor application repositories; the upstream project signing keys, accounts, and release pages are not part of this process.

## Dependency consumption and CI

1. Review changes on `main` and run the checks described in [CONTRIBUTING.md](./CONTRIBUTING.md), including the live-server cases needed by the changes.
2. Confirm that `go.mod`, helper imports, example modules, and documentation use the `github.com/openstor/openstor-sdk/v8` module path. Breaking major-version changes follow Go module path rules.
3. Review `libraryVersion` in [api.go](./api.go). It is part of the inherited client user agent; change it deliberately when updating client behavior, without replacing upstream copyright notices or protocol identifiers.
4. Do not create repository version/release tags, GitHub Releases, release artifacts, or release notes for this library. The checked-in [workflows](./.github/workflows) run tests, lint, and vulnerability scanning on `main` and pull requests only.
5. Consumers pin a concrete SDK commit in `go.mod` with `go get github.com/openstor/openstor-sdk/v8@<commit-sha>`, which generates the Go pseudo-version. Never hand-write a bare SHA or fabricate a pseudo-version, and never skip `go.sum` or fresh empty `GOMODCACHE` verification.
6. Application releases pin concrete SDK and kits commits, record those commits in their release manifests, and verify `go.mod` and `go.sum` with `GOWORK=off` and a fresh empty `GOMODCACHE`. Changes to SDK dependencies such as `github.com/openstor/openstor-kits` follow the same commit pseudo-version rule.

## Attribution

Use your own name and contact information for commits. Keep [LICENSE](./LICENSE), [NOTICE](./NOTICE), and original source copyright headers intact. Do not attribute commits to an upstream project account.
