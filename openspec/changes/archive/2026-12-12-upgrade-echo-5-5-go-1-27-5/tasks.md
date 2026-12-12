# Tasks

## 1. Upgrade

- [x] 1.1 Run `go get github.com/labstack/echo/v5@v5.5.0` (no `go mod tidy`: the current `go.mod` is not tidy and
  tidying it would reshuffle unrelated requirements); verify `go.mod` requires `echo/v5 v5.5.0` and `go mod verify` passes
- [x] 1.2 Set `go 1.27.5` in `go.mod`; verify `go version` in the module reports go1.27.5
- [x] 1.3 Change the `Dockerfile` backend stage to `golang:1.27.5-alpine`; verify `grep -c 'golang:1.27.5-alpine' Dockerfile` is 1 and `grep -rn '1\.27\.3' go.mod Dockerfile .github` finds nothing

## 2. Verification

- [x] 2.1 `go build` and `go vet` on `.`, `./cmd/...`, `./internal/...` pass
- [x] 2.2 Add `TestRecordingStreamStatus` in `internal/server/recordings_test.go`: a `Stream` whose reader fails before
  the first byte returns a non-200 status, and a reader that succeeds returns 200 with its body; verify with
  `go test ./internal/server -run TestRecordingStreamStatus -count=1`
- [x] 2.3 `go test ./cmd/... ./internal/... -count=1` passes
- [x] 2.4 `make docker-binary` succeeds (Docker build with lint and Go/frontend tests) and `bin/goguacamole version` runs
- [x] 2.5 Add the upgrade to `CHANGELOG.md` and promote `[Unreleased]` to a `## [0.6.3] — <date>` section, which
  `.github/workflows/release.yml` reads for the release notes; verify `grep -n '## \[0.6.3\]' CHANGELOG.md`

## Workflow follow-up

- Archive the change with `openspec archive upgrade-echo-5-5-go-1-27-5`
- Commit, push, wait for CI to pass, tag `v0.6.3` and confirm the release workflow publishes it with the 0.6.3 notes
