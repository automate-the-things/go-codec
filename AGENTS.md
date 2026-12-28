# AGENTS.md

> **Status: NORMATIVE** · Scope: go-codec · Last verified: 2026-12-28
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
- `examples/`: runnable programs

## Commands

| Command | What it does |
|---|---|
| `make build` | Builds every package and the examples |
| `make test` | Runs the tests of each package under `pkg/` with the race detector; `make test-json` runs one package |
| `go test ./...` | Also covers the root package and `internal/releasetest`, which `make test` skips |
| `make integration-test` | Runs the `pkg/` tests with `-tags=integration`. No test uses that tag today, so it runs the same tests as `make test` |
| `make coverage` | Prints the total coverage of each package under `pkg/`; no threshold |
| `make test-coverage` | Runs `make test`, then fails if combined coverage is below 95% |
| `make fmt-check vet` | Fails on unformatted code, then runs `go vet` |
| `make lint` | Runs `golangci-lint`, then `actionlint` on the workflows |
| `make security` | Runs `gosec`, `govulncheck`, `go mod verify` and a `trivy` file scan, then builds the Docker image and scans it with `trivy` |
| `make generate generate-examples` | Regenerates `.pb.go` files older than their `.proto` files; needs `protoc` and `protoc-gen-go` |

`make lint` and `make security` fail when a tool they need is missing.

## Rules

- **The import is the opt-in.** Each codec package calls `codec.RegisterCodec` in `init()`. Do not add build tags or stub files for codecs.
- A codec package must not import another codec package. Only `pkg/factory` imports them all.
- A new format needs a `Type` constant, a package under `pkg/`, an import and a `case` in `pkg/factory`, its name in the package lists in `.github/workflows/ci.yml`, and a guide in `docs/`.
- Put tests beside the code in `_test.go` files, and benchmarks in `_bench_test.go` files.
- Keep combined coverage of `pkg/` at 95% or higher. CI enforces it.
- CI also builds and tests with `GODEBUG=fips140=only` on the pinned Go Cryptographic Module v1.26.0 (`GOFIPS140=v1.26.0`), and also tests on `GOFIPS140=latest`. The code must pass on both.
- Do not edit `.pb.go` files by hand. Change the `.proto` file, regenerate, and commit both.
- Describe a change that affects callers in `changelog.d/<feature>.md`, where `<feature>` is the feature's name in `docs/SPEC.md`, for example `changelog.d/json-codec.md`. The release recipe moves these files into `CHANGELOG.md`; do not edit that file.
- Put a changelog entry under a heading such as `### Fixed`, in the form `- **json-codec**: <outcome for a caller>. ([#N](../../issues/N))`, in at most two sentences. A breaking change goes under `### Changed`, starts with `**BREAKING** json-codec:` and links the migration note in the `## Upgrading` section of `docs/README.md`; the first breaking change adds that section.
- CI, lint, test-only, refactor and docs-only changes get no changelog entry.
- Update the guide in `docs/` in the same change as the behavior it describes.

## Documentation

- `docs/README.md`: index of the guides
- `docs/<feature>/user.md`: the guide for a feature that has its own folder, for example `docs/json-codec/user.md`
