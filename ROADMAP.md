# go-codec roadmap

> **Status: REFERENCE** · Last verified: 2026-12-27
> Orders the features in [docs/SPEC.md](docs/SPEC.md). Changes are proposed by docs-only PR.

## Mission

Layer 0 library: multi-format serialization behind one common `Codec[T]` interface.
Formats: JSON, YAML, TOML, MessagePack, BSON, CBOR and Protocol Buffers.
Gives every consuming project consistent encoding with no in-house dependencies.

## Milestones

- [Dev complete](../../milestone/1) — target kind: RC — projected date: not set

## Complete

- **codec-interface** — one generic interface for bytes and streams — [1.0.0](CHANGELOG.md#100---2024-11-22) — done
- **json-codec** — JSON encoding and decoding — [1.0.0](CHANGELOG.md#100---2024-11-22) — done
- **yaml-codec** — YAML encoding and decoding — [1.0.0](CHANGELOG.md#100---2024-11-22) — done
- **toml-codec** — TOML encoding and decoding — [1.0.0](CHANGELOG.md#100---2024-11-22) — done
- **msgpack-codec** — MessagePack encoding and decoding — [1.0.0](CHANGELOG.md#100---2024-11-22) — done
- **bson-codec** — BSON encoding and decoding — [1.0.0](CHANGELOG.md#100---2024-11-22) — done
- **protobuf-codec** — Protocol Buffers encoding and decoding — [1.0.0](CHANGELOG.md#100---2024-11-22) — done
- **buffer-reuse** — marshal into caller-supplied buffers — [1.1.0](CHANGELOG.md#110---2024-11-23) — done
- **codec-factory** — select a codec at runtime from `pkg/factory` — [1.2.0](CHANGELOG.md#120---2024-12-22) — done
- **cbor-codec** — CBOR encoding and decoding — [1.2.0](CHANGELOG.md#120---2024-12-22) — done
- **cbor-codec** — caller-set decode and encode options — [1.5.0-alpha](CHANGELOG.md#150-alpha---2026-10-09) — done
- **codec-registry** — runtime codec discovery — [1.3.0](CHANGELOG.md#130---2025-01-10) — done
- **codec-registry** — importing a codec package registers it — [1.5.0-alpha](CHANGELOG.md#150-alpha---2026-10-09) — done
- **docs-index-and-banners** — docs carry an index, status banners and stamps — [#34](../../issues/34) — done
- **docs-match-main** — the documentation describes what main does today — [#65](../../issues/65) — done

## Now

- **fips** — the FIPS check runs on the module every project uses — [#81](../../issues/81) — open
- **release-readiness** — the repository is ready for public release — [#27](../../issues/27) — open

## Next

Nothing queued.

## Later

- **sbom** — signed SBOM per release artifact and a licence check on every PR — [#62](../../issues/62) — open

## Future

Nothing accepted.

## Dependencies

- Up: none; `go.mod` requires no in-house modules.
- Down: go-qrdb, go-xkms, go-quicbaas and go-trusted-platform import it; none is blocked on it.
- Standards watch: none; no draft standard is pinned.
