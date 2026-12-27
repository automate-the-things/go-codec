# Core API

> **Status: NORMATIVE** · Last verified: 2026-12-27
> Description of the interfaces in the root package `codec` and the behavior all codecs share. A difference between this guide and the code is a defect.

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
`cbor.NewWithOptions` wraps them in a `*cbor.OptionsError`. These mistakes
cause a panic instead:

- a nil [Protocol Buffers](../protobuf-codec/user.md#usage) destination message
- a nil `*T` destination in YAML or Protocol Buffers, in MessagePack if `T` is
  `map[string]any`, `map[string]string` or `[]string`, or in BSON if `T`
  implements `bson.Unmarshaler` and its method does not handle nil; the other
  cases return an error
- encoding a [YAML](../yaml-codec/user.md#notes) value of an unsupported type
- an invalid `yaml` struct tag, such as an unknown option or one name used by
  two fields; all four [YAML](../yaml-codec/user.md#notes) methods panic
- encoding a nil value in [TOML](../toml-codec/user.md#usage) when `T` is an
  interface type such as `any`
- encoding a nil pointer whose marshal method has a value receiver, as in a nil
  `*time.Time`, where the codec calls that method:
  - [TOML](../toml-codec/user.md#values) and [BSON](../bson-codec/user.md#values)
    (`MarshalBSON`): `T` itself is the nil pointer
  - [YAML](../yaml-codec/user.md#values): an interface value inside `T`, such as
    an `any` field, holds it
  - [JSON](../json-codec/user.md#values), BSON and
    [MessagePack](../msgpack-codec/user.md#values): an interface value inside `T`
    holds it, and the interface type has the marshal method, as
    `json.Marshaler` does
- encoding a `uintptr` in [MessagePack](../msgpack-codec/user.md#values), unless
  its type has a marshal method
- encoding, in [CBOR](../cbor-codec/user.md#values) with default options, a type
  that has `MarshalText` but not `MarshalCBOR` or `MarshalBinary`, if it is a
  channel, function, complex or `uintptr` type, or a slice or map of these
- a nil `io.Reader`, or a nil `io.Writer` when there is output to write, in
  every format

Related guides:

- [Codec registry](../codec-registry/user.md): which formats a program has linked
- [Codec factory](../codec-factory/user.md): choosing a format at run time
- [Buffer reuse](../buffer-reuse/user.md): `OptimizedCodec[T]` and `pkg/pool`

## Stream behavior

Each `Encode` and `Decode` call is independent; nothing carries over to the
next call. Give each value its own reader.

| Format | `Decode` reads |
|--------|----------------|
| BSON, TOML, Protocol Buffers | Until EOF, then decodes the whole input. Exception: if `T` is `bson.Raw` or implements `bson.Unmarshaler`, [BSON](../bson-codec/user.md#usage) drops the bytes after the first document without an error |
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
In BSON and MessagePack, truncated input can return `io.EOF` too.

### Reused destinations

Decode into a new variable for each value. Except in Protocol Buffers, which
clears the message first, a struct field that is absent from the input keeps
the value it already had. Existing map entries are usually kept too, and the
elements of a reused slice can keep old field values.

### Unknown fields

Input fields that a struct `T` does not have are ignored without an error.
Protocol Buffers keeps them in the message as unknown fields. A CBOR codec from
[`cbor.NewWithOptions`](../cbor-codec/user.md#decode-strictness) returns an
error for them if `DecOptions.ExtraReturnErrors` includes
`ExtraDecErrorUnknownField`.

### Values a format cannot carry

| Format | Channel or function | Integer too large for the destination | Invalid UTF-8 in a string |
|--------|---------------------|---------------------------------------|---------------------------|
| [JSON](../json-codec/user.md#values) | Error | Error | Each bad byte becomes U+FFFD, without an error |
| [YAML](../yaml-codec/user.md#values) | Panic | Error, but some integers outside the 64-bit range give a wrong value in a 64-bit field | Written as `!!binary` and restored; raw bad bytes in the input are an error |
| [TOML](../toml-codec/user.md#values) | Error | Error, but a negative integer wraps in a `uint64` or 64-bit `uint` | Encodes without an error; decoding returns an error |
| [MessagePack](../msgpack-codec/user.md#values) | Error | Wraps, without an error | Kept, without an error |
| [BSON](../bson-codec/user.md#values) | Error | Error; encoding a `uint64` above `math.MaxInt64` is an error too | Kept, without an error |
| [CBOR](../cbor-codec/user.md#values) | Error | Error | Encodes without an error; decoding returns an error |
| [Protocol Buffers](../protobuf-codec/user.md#values) | Not possible in a message | Keeps the low 32 bits in an `int32` or `uint32`, without an error | proto3: error in both directions; proto2: kept |

The table shows the default options, and types without a marshal method.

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

## Troubleshooting

| Symptom | Cause | Fix |
|---------|-------|-----|
| `codec: "..." is not supported in this build` | No imported package registers that type, the name is unknown, or `factory.New` got a custom type | Import the format package or `pkg/factory`; check the name against [codec types](#codec-types); create a custom type's codec directly, not with `factory.New` |
| The second `Decode` on one reader fails or skips a value | The first call read past its value ([stream behavior](#stream-behavior)) | Give each value its own reader, or use the format library's decoder |
| A decoded value has data from an earlier one | The destination was reused ([reused destinations](#reused-destinations)) | Decode into a new variable |
| A field stays empty and no error is returned | The input name does not match the field's tag for that format ([unknown fields](#unknown-fields)) | Tag the field for every format you decode |
| Decoding Protocol Buffers panics | The destination message is nil | Pass a pointer to a non-nil message, as in the [guide](../protobuf-codec/user.md#usage) |
