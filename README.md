# go-codec

> **Status: REFERENCE** · Last verified: 2026-12-23
> Overview of the go-codec library. The code is authoritative.

A generic codec library for Go with a unified API across multiple serialization formats, for programs that read or write more than one format or choose the format at run time.

## Features

- **Unified API** - Same interface for all formats
- **Go Generics** - Type-safe encoding/decoding
- **7 Formats** - JSON, YAML, TOML, MessagePack, BSON, CBOR, Protocol Buffers
- **Modular Imports** - A program links only the codec packages it imports
- **Strict CBOR** - Decode options for untrusted input

See the [specification](docs/SPEC.md) for every feature's requirements and status, and the [roadmap](ROADMAP.md) for what comes next.

## Install

This README describes `main`, which requires Go 1.27.5 or later. The newest
prerelease is `v1.5.1-alpha`. Name the version to install it:

```bash
go get github.com/jeremyhahn/go-codec@v1.5.1-alpha
```

Without a version, `go get github.com/jeremyhahn/go-codec` installs the newest
stable release, `v1.4.0`. That release differs from this README:

- It requires Go 1.26.6 or later.
- Each codec needs a build tag: `codec_json`, `codec_yaml`, `codec_toml`,
  `codec_msgpack`, `codec_bson`, `codec_cbor` or `codec_protobuf`. For example:
  `go build -tags codec_json,codec_yaml ./...`.
- Without its tag, a codec still compiles, but it is not registered and every
  call returns `codec.ErrCodecNotSupported`. This also applies to codecs
  reached through `pkg/factory`.
- CBOR has no `NewWithOptions`, so it has no strict decode options.

## Quick Start

### Direct Import (Recommended)

Import only the codec you need:

```go
package main

import (
    "fmt"
    "log"

    "github.com/jeremyhahn/go-codec/pkg/json"
)

type User struct {
    Name  string `json:"name"`
    Email string `json:"email"`
}

func main() {
    c := json.New[User]()

    data, err := c.Marshal(User{Name: "Alice", Email: "alice@example.com"})
    if err != nil {
        log.Fatal(err)
    }

    var user User
    if err := c.Unmarshal(data, &user); err != nil {
        log.Fatal(err)
    }
    fmt.Println(user.Name)
}
```

### Factory (All Codecs)

Use the factory to choose a codec at run time. Importing `pkg/factory` links
and registers all seven codecs:

```go
import (
    "github.com/jeremyhahn/go-codec"
    "github.com/jeremyhahn/go-codec/pkg/factory"
)

c, err := factory.New[User](codec.JSON)
if err != nil {
    return err // unknown type, or codec.ProtoBuf
}
data, err := c.Marshal(user)
```

Protocol Buffers has its own constructor, `factory.NewProtoBuf`.

## Available Codecs

Import paths are relative to `github.com/jeremyhahn/go-codec`.

| Format | Import | Struct Tag | Guide |
|--------|--------|------------|-------|
| JSON | `pkg/json` | `json:"name"` | [json-codec](./docs/json-codec/user.md) |
| YAML | `pkg/yaml` | `yaml:"name"` | [yaml-codec](./docs/yaml-codec/user.md) |
| TOML | `pkg/toml` | `toml:"name"` | [toml-codec](./docs/toml-codec/user.md) |
| MessagePack | `pkg/msgpack` | `msgpack:"name"` | [msgpack-codec](./docs/msgpack-codec/user.md) |
| BSON | `pkg/bson` | `bson:"name"` | [bson-codec](./docs/bson-codec/user.md) |
| CBOR | `pkg/cbor` | `cbor:"name"` | [cbor-codec](./docs/cbor-codec/user.md) |
| Protocol Buffers | `pkg/protobuf` | (generated) | [protobuf-codec](./docs/protobuf-codec/user.md) |

## Choosing Codecs

Each codec registers itself when its package is imported. To keep a binary
small, import the codec packages you use instead of `pkg/factory`.

Query the registered codecs at run time:

```go
import "github.com/jeremyhahn/go-codec"

for _, t := range codec.SupportedCodecs() {
    fmt.Println(t) // only the codecs whose packages are imported
}

if codec.IsSupported(codec.CBOR) {
    // use CBOR
}
```

## API

All codecs implement the same interface:

```go
type Codec[T any] interface {
    Encode(w io.Writer, data T) error
    Decode(r io.Reader, data *T) error
    Marshal(data T) ([]byte, error)
    Unmarshal(data []byte, v *T) error
}
```

[docs/codec-interface/user.md](./docs/codec-interface/user.md) covers stream
behavior, errors and troubleshooting. The [registry](docs/codec-registry/user.md), the
[factory](docs/codec-factory/user.md) and [buffer reuse](docs/buffer-reuse/user.md) have their own guides.

## Examples

Runnable programs are in [examples/](./examples/). From the repository root:

```bash
go run ./examples           # the six other formats, through pkg/factory
go run ./examples/protobuf  # Protocol Buffers
```

`make examples` runs both. It needs `protoc` and `protoc-gen-go` if
`person.proto` has a newer file time than `person.pb.go`, which can happen
after a clone.

### Stream Encoding

```go
c := json.New[User]()

// Write to any io.Writer
var buf bytes.Buffer
if err := c.Encode(&buf, user); err != nil {
    return err
}

// Read one value from any io.Reader
var result User
if err := c.Decode(&buf, &result); err != nil {
    return err
}
```

Use a separate reader for each value: `Decode` can consume input past the
value it returns.

### Protocol Buffers

```go
import "github.com/jeremyhahn/go-codec/pkg/protobuf"

// *pb.User is generated by protoc-gen-go
c := protobuf.New[*pb.User]()
data, err := c.Marshal(user)
```

### Buffer Reuse

JSON and MessagePack can marshal into a buffer you supply:

```go
c := json.NewPool[User]()
buf := make([]byte, 0, 1024)

for _, user := range users {
    out, err := c.MarshalTo(buf, user)
    if err != nil {
        return err
    }
    process(out) // out can share memory with buf: do not keep it
}
```

## Performance

Sample results, first published in December 2025 (ns/op, lower is better). Run `make bench` for your hardware.

| Format | Marshal | Unmarshal |
|--------|---------|-----------|
| Protocol Buffers | 219 | 245 |
| CBOR | 668 | 792 |
| JSON | 874 | 2,036 |
| MessagePack | 1,062 | 803 |
| BSON | 1,191 | 1,785 |
| TOML | 16,721 | 19,253 |
| YAML | 20,104 | 31,589 |

The Protocol Buffers benchmark uses a three-field message; the others use a
five-field struct.

## Documentation

- [Specification](docs/SPEC.md): every feature, its requirements and its status
- [Roadmap](ROADMAP.md): the current milestone and planned work
- [Guides](docs/README.md): the core API, registry, factory, buffer reuse and each format

## Development

```bash
make test      # Run the tests of each package under pkg/ with the race detector
make bench     # Run benchmarks
make coverage  # Print total test coverage for each package under pkg/
make lint      # Run golangci-lint and actionlint
make ci-local  # Run most CI checks with local tools (not the FIPS job)
```

`make test` and `make coverage` do not test the root package or `internal/`;
`go test ./...` tests every package. `make coverage` hides the test output and
enforces no minimum. `make test-coverage` runs the `make test` tests and fails
if their combined coverage is below 95%.

`make help` lists the main targets.

## License

[Apache 2.0](LICENSE)
