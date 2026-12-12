# Design

## Context

Go version is declared in two places: the `go` directive in `go.mod` (CI, release and Docker publish workflows read
it via `setup-go` `go-version-file`) and the `golang:<ver>-alpine` builder image in `Dockerfile`. Echo is pinned in
`go.mod`. A trial `go get github.com/labstack/echo/v5@v5.5.0` followed by `go build` and `go vet` on the project
packages passed without code edits.

## Goals / Non-Goals

**Goals:**
- Pin Echo v5.5.0 and Go 1.27.5 everywhere the version is declared.

**Non-Goals:**
- Upgrading other Go modules or frontend dependencies.
- Adopting new Echo v5.5.0 APIs.

## Decisions

- **Upgrade only Echo, not `go get -u ./...`.** Keeps the diff and risk to the asked-for dependency; `go mod tidy`
  may still bump Echo's own transitive requirements, which is accepted.
- **Set `go 1.27.5` in `go.mod`** rather than adding a `toolchain` line: the workflows already derive the Go version
  from this directive, so one edit moves CI, release and local builds together.

## Risks / Trade-offs

- [Echo v5.5.0 behavior changes] → audited against the code: Echo's StartTLS, JSONP, CSRF/CORS/Decompress/BodyDump
  middleware, `Router.Remove` and `AutoHandleHEAD` are not used (LDAP StartTLS is go-ldap, unrelated). `Bind`
  targets have no embedded pointers; the full Go test suite covers the binding handlers. `Context.Stream` serves
  recordings from a local `*os.File` or a remote object-storage reader; neither flushes before the first chunk, so a
  successful stream keeps its 200. A remote read that fails before the first chunk now reaches the error handler
  (error status) instead of an empty 200: accepted as a fix and pinned by a test in
  `internal/server/recordings_test.go`.
- [Compile-only checks miss the Docker build] → `make docker-binary` (lint + Go and frontend tests inside the image)
  must pass, and CI must be green before the tag.
- [Requiring Go 1.27.5 locally] → developers on an older 1.27.x get it downloaded automatically via `GOTOOLCHAIN=auto`
  or use `make docker-binary`.

## Migration Plan

Ship in the next patch release. Rollback is reverting the commit (restores v5.4.2 / 1.27.3).
