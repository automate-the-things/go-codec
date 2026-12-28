# CLAUDE.md

> **Status: NORMATIVE** · Scope: go-codec · Last verified: 2026-12-27
> Rules for contributors. Conflicts with this file are defects.
> `CLAUDE.md` and `AGENTS.md` are identical below the title. Edit both together.

go-codec is a Go library that encodes and decodes JSON, YAML, TOML, MessagePack, BSON, CBOR and Protocol Buffers through one generic `Codec[T]` interface.

## Layout

- `codec.go`: the `Codec[T]` and `OptimizedCodec[T]` interfaces and the `Type` constants
- `supported.go`: codec registration, `SupportedCodecs`, `IsSupported`, `ErrCodecNotSupported`
- `pkg/{json,yaml,toml,msgpack,bson,cbor,protobuf}`: one package per format
- `pkg/factory`: builds a codec from its `Type`; importing it links all seven formats
- `pkg/pool`: the shared buffer pool
- `internal/releasetest`: tests for the `make release-alpha` recipe
- `internal/citest`: tests for the CI helper scripts in `scripts/`; those of `ci-affected.py` skip without python3
- `build/docker/devcontainer/`: the images CI runs in, with one tool pin file
- `scripts/`: helpers the workflows and the Makefile call; `scripts/depscheck` is a Go program
- `examples/`: runnable programs

## Commands

| Command | What it does |
|---|---|
| `make build` | Builds every package, normally and with the FIPS module, and the examples |
| `make test` | Runs the tests of each package under `pkg/` with the race detector; `make test-json` runs one package |
| `go test ./...` | Also covers the root package, `internal/releasetest`, `internal/citest` and `scripts/depscheck`, which `make test` skips |
| `make integration-test` | Runs the integration tests in the integration image; build it first with `make docker-build-it`. No test uses the `integration` tag today |
| `make coverage` | Runs `make test-coverage`, then `go test ./...` with `GODEBUG=fips140=only` |
| `make test-coverage` | Runs `make test`, then fails if combined coverage is below 95% |
| `make fmt-check vet` | Fails on unformatted code, then runs `go vet` |
| `make lint` | Runs `make fmt-check`, `go vet`, `golangci-lint`, then `actionlint` on the workflows |
| `make security` | Runs `gosec`, `govulncheck`, `go mod verify` and a `trivy` file scan |
| `make trivy-image` | Builds the image of the root `Dockerfile` and scans it with `trivy` |
| `make deps-check` | Fails when a dependency has been behind its latest version for over 7 days without a stated reason, or has a known vulnerability; `make deps-bump` updates them |
| `make generate generate-examples` | Regenerates `.pb.go` files older than their `.proto` files; needs `protoc` and `protoc-gen-go` |

`make lint` and `make security` fail when a tool they need is missing.

## Rules

- **The import is the opt-in.** Each codec package calls `codec.RegisterCodec` in `init()`. Do not add build tags or stub files for codecs.
- A codec package must not import another codec package. Only `pkg/factory` imports them all.
- A new format needs a `Type` constant, a package under `pkg/`, an import and a `case` in `pkg/factory`, and a guide in `docs/`.
- Put tests beside the code in `_test.go` files, and benchmarks in `_bench_test.go` files.
- Keep combined coverage of `pkg/` at 95% or higher. CI enforces it.
- CI also builds and tests with `GODEBUG=fips140=only`. The code must pass in that mode.
- Do not edit `.pb.go` files by hand. Change the `.proto` file, regenerate, and commit both.
- Describe a change that affects callers in `changelog.d/<feature>.md`, where `<feature>` is the feature's name in `docs/SPEC.md`, for example `changelog.d/json-codec.md`. The release recipe moves these files into `CHANGELOG.md`; do not edit that file.
- Put a changelog entry under a heading such as `### Fixed`, in the form `- **json-codec**: <outcome for a caller>. ([#N](../../issues/N))`, in at most two sentences. A breaking change goes under `### Changed`, starts with `**BREAKING** json-codec:` and links the migration note in the `## Upgrading` section of `docs/README.md`; the first breaking change adds that section.
- CI, lint, test-only, refactor and docs-only changes get no changelog entry.
- Update the guide in `docs/` in the same change as the behavior it describes.

## Documentation

- `docs/README.md`: index of the guides
- `docs/<feature>/user.md`: the guide for a feature that has its own folder, for example `docs/json-codec/user.md`
