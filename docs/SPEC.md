# go-codec specification

> **Status: NORMATIVE** · Scope: go-codec · Last verified: 2026-12-27
> Conflicts with this document are defects. Fix them here first.

## Purpose

go-codec is a Layer 0 Go library: multi-format serialization behind one generic `Codec[T]` interface.
It supports JSON, YAML, TOML, MessagePack, BSON, CBOR and Protocol Buffers.
Go projects import it for consistent encoding, and it requires no in-house modules.

## Boundaries

- Owns: the `Codec[T]` and `OptimizedCodec[T]` interfaces, the codec type constants and runtime registry, one package per format, and the factory.
- Owns: buffer reuse helpers for high-throughput encoding (`pkg/pool`, and `NewPool` in `pkg/json` and `pkg/msgpack`).
- Never: depends on another in-house module.
- Never: does transport, storage, schema management or protobuf code generation; the consumer supplies generated protobuf types.
- Never: uses build tags to choose codecs; the import is the opt-in.

## Features

| Feature | Status | Requirements | Detail |
|---------|--------|--------------|--------|
| codec-interface | shipped | Every codec implements `Codec[T]` in [codec.go](../codec.go). `Marshal` and `Unmarshal` work on bytes. `Encode` writes to an `io.Writer` and `Decode` reads from an `io.Reader`. Usage: [codec-interface](codec-interface/user.md). | [codec-interface](codec-interface/) |
| codec-registry | shipped | Importing a codec package registers it in `init()` through `RegisterCodec` ([supported.go](../supported.go)). `SupportedCodecs` returns the registered codecs in sorted order. `IsSupported` reports whether one codec is registered. Usage: [codec-registry](codec-registry/user.md). | [codec-registry](codec-registry/) |
| codec-factory | shipped | `factory.New` selects a codec by `codec.Type` at runtime and returns `ErrCodecNotSupported` for an unregistered type. Importing `pkg/factory` registers all seven codecs. Protocol Buffers uses `factory.NewProtoBuf`; `factory.New` returns an error for it. Usage: [codec-factory](codec-factory/user.md). | [codec-factory](codec-factory/) |
| json-codec | shipped | `pkg/json` encodes and decodes JSON with `json` struct tags. Usage: [json-codec](json-codec/user.md). | [json-codec](json-codec/) |
| yaml-codec | shipped | `pkg/yaml` encodes and decodes YAML with `yaml` struct tags. Usage: [yaml-codec](yaml-codec/user.md). | [yaml-codec](yaml-codec/) |
| toml-codec | shipped | `pkg/toml` encodes and decodes TOML with `toml` struct tags. Usage: [toml-codec](toml-codec/user.md). | [toml-codec](toml-codec/) |
| msgpack-codec | shipped | `pkg/msgpack` encodes and decodes MessagePack with `msgpack` struct tags. Usage: [msgpack-codec](msgpack-codec/user.md). | [msgpack-codec](msgpack-codec/) |
| bson-codec | shipped | `pkg/bson` encodes and decodes BSON with `bson` struct tags. Usage: [bson-codec](bson-codec/user.md). | [bson-codec](bson-codec/) |
| cbor-codec | shipped | `pkg/cbor` encodes and decodes CBOR with `cbor` struct tags. `New` uses lenient default options. `NewWithOptions` takes decode and encode options, so a caller can refuse unsafe input. Invalid options fail at construction with an `*OptionsError` that matches `ErrInvalidOptions`. Usage: [cbor-codec](cbor-codec/user.md). | [cbor-codec](cbor-codec/) |
| protobuf-codec | shipped | `pkg/protobuf` encodes and decodes generated Protocol Buffers messages. The type parameter must implement `proto.Message`. Decoding needs a non-nil destination message. Usage: [protobuf-codec](protobuf-codec/user.md). | [protobuf-codec](protobuf-codec/) |
| buffer-reuse | shipped | `NewPool` in `pkg/json` and `pkg/msgpack` returns a codec that implements `OptimizedCodec[T]`. `MarshalTo` writes into the caller's buffer and allocates when its capacity is too small. `AppendMarshal` appends to the caller's buffer. `UnmarshalFrom` decodes like `Unmarshal` and ignores its scratch buffer. `pkg/pool` pools `bytes.Buffer` values and drops those over 64 KiB. Usage: [buffer-reuse](buffer-reuse/user.md). | [buffer-reuse](buffer-reuse/) |
| fips | in progress | The module builds and its unit tests pass under `GODEBUG=fips140=only`. The build check and the tests use the Go Cryptographic Module v1.26.0, and also run on `latest` ([#81](../../../issues/81)). The library uses no cryptographic algorithm of its own and publishes no FIPS artifact. | none |
| docs-index-and-banners | shipped | [docs/README.md](README.md) indexes the codec guides. The index and every guide carry a status banner and a `Last verified:` stamp. | none |
| release-readiness | in progress | The repository is ready for public release ([#27](../../../issues/27)). The published tree holds no internal addresses, host names, workstation paths or local agent settings. CI fails a change that adds one. | none |
| docs-match-main | shipped | The SPEC statuses and the README describe what main does today ([#65](../../../issues/65)). So do every `docs/<feature>/` folder, the API and SDK reference and the operator guides. | none |
| sbom | planned | Every release publishes a signed CycloneDX JSON SBOM for each artifact it ships, attached to the GitHub release. The artifacts are the Go module and any container image the project releases. Every PR checks the licences of all resolved dependencies against `docs/licence-allowlist`: MIT, BSD-2-Clause, BSD-3-Clause, Apache-2.0, ISC, MPL-2.0 (file-level), and owner-approved exceptions, each with its reason. AGPL, GPL and LGPL are never on the list, and go-codec itself stays Apache-2.0. A licence off the list fails the PR ([#62](../../../issues/62)). | none |

## Interfaces

- SDK: Go module `github.com/jeremyhahn/go-codec`; root package `codec` plus `pkg/json`, `pkg/yaml`, `pkg/toml`, `pkg/msgpack`, `pkg/bson`, `pkg/cbor`, `pkg/protobuf`, `pkg/factory` and `pkg/pool`.
- CLI: none.
- API: none; in-process library only.

## Release criteria

Milestone: [Dev complete](../../../milestone/1).

- Public release readiness ([#27](../../../issues/27)) is closed.
- CI is green on main.
