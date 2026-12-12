# Proposal

## Why

Echo v5.5.0 is the newest release of the HTTP framework and Go 1.27.5 is the newest Go patch release; both bring
upstream bug and security fixes. The project pins Echo v5.4.2 and Go 1.27.3, so it misses them.

## What Changes

- Upgrade `github.com/labstack/echo/v5` from v5.4.2 to v5.5.0 (`go.mod`/`go.sum`).
- Raise the Go toolchain from 1.27.3 to 1.27.5: the `go` directive in `go.mod` (CI and release read it through
  `go-version-file`) and the backend build image in `Dockerfile` (`golang:1.27.5-alpine`).
- No application code changes: the project builds and vets unchanged against Echo v5.5.0. Of the behavior changes
  Echo v5.5.0 lists (StartTLS, JSONP, Stream, CSRF, embedded-pointer binding, `Router.Remove`), the project uses only
  `Bind` (request structs without embedded pointers: no change) and `Context.Stream` (recording playback).
- One observable improvement: a recording served from object storage whose read fails before the first byte now
  returns an error response through the API error handler instead of an empty `200 OK`. Local files are unaffected.
  A test pins this.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None (`skip_specs: true`): a dependency and toolchain upgrade. Its one observable effect, an error status instead of
an empty `200 OK` when a remote recording read fails before the first byte, fixes a failure mode no spec
requirement covers; existing requirements are unchanged.

## Impact

- Files: `go.mod`, `go.sum`, `Dockerfile`, `CHANGELOG.md`.
- Builds: local, Docker (`make docker-binary`), CI and release workflows all move to Go 1.27.5.
- Runtime: the HTTP server, routing, middleware and WebSocket tunnel now run on Echo v5.5.0.
