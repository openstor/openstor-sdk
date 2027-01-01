# OpenStor SDK Engineering Guide

This file governs `openstor/openstor-sdk` and provides durable rules for future contributors.

## 1. Language

English is canonical for AGENTS files, architecture, design, code comments, identifiers, tests, commits, and normative documentation. Localized README files are optional reading aids only. Preserve historical documents in their original language.

## 2. Repository responsibility

The SDK is the Go client for OpenStor and standard S3. Its module is `github.com/openstor/openstor-sdk/v8`, and its root package is `openstor`. It does not own server, CLI, or Console responsibilities.

### Excluded

- `SelectObjectContent`, `SelectResults`, the Select eventstream, `SelectParameters`, and all Select-only serialization types (`api-select.go` is deleted in full; do not create a Select-serialization file for RestoreObject)
- LDAP STS providers
- RDMA APIs, cgo/C++, and the minio-cpp/libs3rdma build chain
- SSE-KMS (`NewSSEKMS`, `encrypt.KMS`, KMS headers, `NewConfigurationSSEKMS`, `KmsMasterKeyID`, and `UpdateObjectEncryption`)
- SigV2 authentication (`SignatureV2`, `NewStaticV2`, `request-signature-v2.go`, V2 presigning)
- `NewEnvOtterIO`, `NewEnvMinio`, `FileMinioClient`, MinIO-specific providers, OC/MC configuration import, and legacy compatibility wrappers

### Internal library dependency model

- The SDK is an internal library consumed only by OpenStor application repositories (`openstor`, `openstor-cli`, `dashboard`, and migrator E2E).
- It has no independent release flow, release artifacts, release images, or version/release tags. CI runs on `main` only (tests, lint, security, and related checks).
- Consumers pin the SDK in `go.mod` with Go pseudo-versions generated from a concrete commit SHA. Use `go get github.com/openstor/openstor-sdk/v8@<commit-sha>` and let Go write the pseudo-version; never hand-write a bare SHA or fabricate a pseudo-version, and never skip `go.sum` or fresh empty `GOMODCACHE` verification.
- Application releases pin a concrete SDK commit and record it in their release manifests. Verify `go.mod` and `go.sum` with `GOWORK=off` and a fresh empty `GOMODCACHE`.
- The module path stays `github.com/openstor/openstor-sdk/v8`. Breaking major-version changes follow Go module path rules.

## 3. A small, explicit client API is mandatory

1. Public APIs must represent capabilities that actually exist. Do not keep methods that compile but have no supported server path.
2. Complete the `/v8` breaking change in one step, without `/v7` or old-package compatibility layers.
3. Model standard S3 behavior separately from OpenStor extensions. Never present an extension as generic S3 behavior.
4. Removal includes types, methods, examples, tests, documentation, and example modules.
5. Do not provide fallbacks, shims, or dual implementations for old configuration, environment variables, or clients.

## 4. Removal and extraction

- Inspect exported types, methods, examples, and downstream consumers before removal. Do not delete only an entry function.
- Extract types still needed by retained features into the correct domain module. Reverse-reference analysis proved that normal `<Days>` `RestoreObject` does not use Select serialization and the server rejects SELECT restore with 501, so delete SDK `SelectParameters` and `api-select.go` in full instead of preserving dead types. Keep normal `RestoreObject` and `examples/s3/restoreobject.go`.
- Do not create `common/util/misc` or a client god object. Types belong to the protocol operation that owns them.

## 5. Credentials and security

- Use `OPENSTOR_*` and the OpenStor CLI configuration format (`$HOME/.openstor-cli/config.json` on Unix; `%USERPROFILE%\openstor-cli\config.json` on Windows), overridden only by `OPENSTOR_SHARED_CREDENTIALS_FILE` and `OPENSTOR_ALIAS`.
- `NewEnvOpenStor` checks `OPENSTOR_ROOT_USER`/`OPENSTOR_ROOT_PASSWORD` first, then `OPENSTOR_ACCESS_KEY`/`OPENSTOR_SECRET_KEY`. Any partially populated credential pair returns an explicit error; anonymous credentials are allowed only when all credential variables are absent.
- Never replay mutations across protocols or expose secrets, tokens, or signing material in errors.
- `EncryptData`/`DecryptData` must derive keys with Argon2id in production code. Never place weak/test-only key derivation functions (such as SHA-256 expansion on a password) or test downgrade helpers in non-test `.go` files — CodeQL `go/weak-sensitive-data-hashing` flags them and production binaries should never contain them. Keep cheap test-only derivers in `_test.go` files and pass them to the concurrency-safe `SetIDKeyForTesting` hook (nil overrides panic; stale restores never clobber newer overrides).
- Use the ordinary Go SigV4 S3 HTTP path. Do not retain SigV2, RDMA build tags, or alternate transports.

## 6. Verification

- Execute unit tests, race tests, example modules, real S3 reads/writes, and normal `<Days>` RestoreObject XML regressions. Also compile standalone files such as `functional_tests.go` explicitly.
- Cover bucket/object validation, empty values, incomplete credentials, cancellation, timeouts, redirects, partial responses, service errors, and stream closure.
- Prove removed APIs, providers, and build chains are absent with negative and static checks, not merely by deleting their tests.
- Verify consumer pins as applications do: generate the dependency with `go get github.com/openstor/openstor-sdk/v8@<commit-sha>` or `go get github.com/openstor/openstor-kits@<commit-sha>`, compile with `GOWORK=off` and a fresh empty `GOMODCACHE`, and confirm `go.mod`/`go.sum` checksums; never hand-write a bare SHA or fabricate a pseudo-version.
- Go dependency checksums (`go.sum`) regenerated or verified against the public module proxy with a fresh empty `GOMODCACHE`; never derive or hand-edit checksums from a warm local cache, workspace checkout, or another repository. Module proxies omit symlinks and other non-module files, so local cache archives can disagree with proxy output.

## 7. Licensing and completion

Preserve MinIO and third-party copyright, LICENSE, NOTICE, CREDITS, and provenance. Direct OpenStor dependencies must not point to soulteary/minio; third-party transitive dependencies remain unchanged. Completion requires a coherent public API, an unharmed RestoreObject path, no Select/LDAP/RDMA residue, and a consumer that compiles in a clean environment with `GOWORK=off` and a fresh empty `GOMODCACHE` from a pinned pseudo-version.
