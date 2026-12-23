### Changed — Go 1.27.5, build tags for make targets, current CI workflows (#60)

- build: Go 1.27.5 in `go.mod`, CI and the Dockerfile, which fixes GO-2026-7038 (`encoding/json`); the Dockerfile's `golang:1.27.5-alpine` base image is pinned by digest (#60)
- build: `GO_BUILD_TAGS` (space or comma separated) adds build tags to the `build`, `vet`, `test-*` and `integration-test-*` targets (#60)
- ci: the CodeQL, failure-issue and code-review workflows move to their current templates, so CodeQL starts on main again, and CI and its gate run on `merge_group` (#60)
