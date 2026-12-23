# Core API

> **Status: REFERENCE** · Last verified: 2026-12-23
> As-built description of the root package `codec`, `pkg/factory` and `pkg/pool`. The code is authoritative.

## Interfaces

Package `codec` (`github.com/jeremyhahn/go-codec`, `codec.go`):

```go
type Codec[T any] interface {
    Encode(w io.Writer, data T) error
    Decode(r io.Reader, data *T) error
    Marshal(data T) ([]byte, error)
    Unmarshal(data []byte, v *T) error
}

type OptimizedCodec[T any] interface {
    Codec[T]
    MarshalTo(buf []byte, data T) ([]byte, error)
    AppendMarshal(buf []byte, data T) ([]byte, error)
    UnmarshalFrom(data []byte, v *T, scratch []byte) error
}
```

Every format package has `New[T]()`, which returns a `*Codec[T]` that
implements `codec.Codec[T]`. Codecs hold no mutable state, so one codec can be
shared between goroutines.

Codec methods return errors from the underlying format library unwrapped.
`cbor.NewWithOptions` wraps them in a `*cbor.OptionsError`.

## Stream behavior

Each `Encode` and `Decode` call is independent; nothing carries over to the
next call. Give each value its own reader.

| Format | `Decode` reads |
|--------|----------------|
| BSON, TOML, Protocol Buffers | Until EOF, then decodes the whole input |
| JSON, YAML, CBOR | One value, but may buffer bytes past it; those bytes are lost |
| MessagePack | One value; may buffer past it unless the reader is also an `io.ByteScanner` (`*bytes.Buffer`, `*bytes.Reader`, `*bufio.Reader`) |

To read several values from one stream, frame them yourself or use the format
library's own decoder.

### Empty input

| Format | `Decode` | `Unmarshal` |
|--------|----------|-------------|
| TOML, Protocol Buffers | No error | No error |
| YAML | `io.EOF` | No error; the destination is unchanged |
| JSON | `io.EOF` | A syntax error |
| BSON, CBOR, MessagePack | `io.EOF` | `io.EOF` |

If empty input is invalid for your program, check for it before you decode.

### Reused destinations

Decode into a new variable for each value. Except in Protocol Buffers, which
clears the message first, a struct field that is absent from the input keeps
the value it already had.

## Buffer reuse

`json.NewPool[T]()` and `msgpack.NewPool[T]()` each return their package's
`*OptimizedCodec[T]`, which implements `codec.OptimizedCodec[T]`. The other
formats have no `NewPool`.

| Method | Result | On error |
|--------|--------|----------|
| `MarshalTo` | Overwrites `buf` from index 0 if its capacity is large enough; otherwise returns a new slice | `nil` |
| `AppendMarshal` | Appends to `buf`, like the built-in `append` | `buf`, unchanged |
| `UnmarshalFrom` | Decodes `data` into `v`, like `Unmarshal`; `scratch` is ignored, so pass `nil` | Returns only the error |

- The slice from `MarshalTo` can share memory with `buf`. Finish with it, or
  copy it, before you reuse `buf`.
- Do not share one `buf` between goroutines.
- `MarshalTo` and `AppendMarshal` can reduce allocations but do not remove them.
- `UnmarshalFrom` reuses no buffer. A `scratch` buffer saves no allocations.

```go
c := json.NewPool[User]()

var buf []byte
for _, user := range users {
    out, err := c.MarshalTo(buf, user)
    if err != nil {
        return err
    }
    if _, err := w.Write(out); err != nil {
        return err
    }
    buf = out // keep the larger buffer if MarshalTo allocated one
}
```

## Codec types

`codec.Type` is a string type:

| Constant | Value | Package |
|----------|-------|---------|
| `codec.JSON` | `json` | `pkg/json` |
| `codec.YAML` | `yaml` | `pkg/yaml` |
| `codec.TOML` | `toml` | `pkg/toml` |
| `codec.MsgPack` | `msgpack` | `pkg/msgpack` |
| `codec.BSON` | `bson` | `pkg/bson` |
| `codec.CBOR` | `cbor` | `pkg/cbor` |
| `codec.ProtoBuf` | `protobuf` | `pkg/protobuf` |

## Registration

A format package registers its type in `init()`, so a type is registered when
the program imports its package, directly or through another package. The root
package registers nothing.

| Function | Purpose |
|----------|---------|
| `codec.SupportedCodecs() []codec.Type` | Registered types, sorted by name |
| `codec.IsSupported(t codec.Type) bool` | Whether `t` is registered |
| `codec.RegisterCodec(t codec.Type)` | Marks `t` as registered; called by the format packages |

All three are safe for concurrent use. `RegisterCodec` records only the name:
it does not make `factory.New` able to build a custom type.

## Factory

Package `factory` (`github.com/jeremyhahn/go-codec/pkg/factory`) builds a codec
from a `codec.Type` chosen at run time. Importing it links all seven formats.

```go
func New[T any](codecType codec.Type) (codec.Codec[T], error)
func NewProtoBuf[T protobuf.ProtoMessage]() (codec.Codec[T], error)
```

| Call | Result |
|------|--------|
| `New` with a type that is not registered | `codec.ErrCodecNotSupported` |
| `New(codec.ProtoBuf)` | An untyped error; use `NewProtoBuf` |
| `New` with a custom type added by `RegisterCodec` | An untyped error |
| `NewProtoBuf` | The error is always `nil` |

`New` returns standard codecs. For buffer reuse, call `NewPool` in the format
package. For CBOR options, call [`cbor.NewWithOptions`](../cbor-codec/user.md#decode-strictness).

`New` does not check that `T` suits the format; an unsuitable `T` fails when
you call the codec. If the format is chosen at run time:

- Use a struct or a map for `T`. TOML and BSON cannot encode a bare scalar or
  a slice.
- Give each field a tag for every format you accept. See `Person` in
  [`examples/main.go`](../../examples/main.go).

`codec.ErrCodecNotSupported` is a struct returned by value, with the rejected
type in `CodecType`:

```go
c, err := factory.New[User](codec.Type(name))
var unsupported codec.ErrCodecNotSupported
if errors.As(err, &unsupported) {
    return fmt.Errorf("unknown format %q", unsupported.CodecType)
}
if err != nil {
    return err
}
```

## Buffer pool

Package `pool` (`github.com/jeremyhahn/go-codec/pkg/pool`) is the shared
`bytes.Buffer` pool behind the `OptimizedCodec` types.

| Identifier | Behavior |
|------------|----------|
| `GetBytesBuffer() *bytes.Buffer` | Returns an empty buffer |
| `PutBytesBuffer(buf *bytes.Buffer)` | Resets `buf` and returns it to the pool; ignores `nil` and buffers whose capacity exceeds `Size64K` |
| `Size64K` | 65536 bytes |

```go
buf := pool.GetBytesBuffer()
defer pool.PutBytesBuffer(buf)
```

Do not use the buffer, or a slice from its `Bytes()`, after `PutBytesBuffer`.
