# Codec factory

> **Status: NORMATIVE** · Last verified: 2026-12-26
> Usage of `pkg/factory/`. A difference between this guide and the code is a defect.

Package `factory` (`github.com/jeremyhahn/go-codec/pkg/factory`) builds a codec
from a `codec.Type` chosen at run time. Importing it links all seven formats.

```go
func New[T any](codecType codec.Type) (codec.Codec[T], error)
func NewProtoBuf[T protobuf.ProtoMessage]() (codec.Codec[T], error)
```

| Call | Result |
|------|--------|
| `New` with a type that is not registered | `codec.ErrCodecNotSupported` |
| `New(codec.ProtoBuf)` | `factory.ErrUseNewProtoBuf`; use `NewProtoBuf` |
| `New` with a custom type added by `RegisterCodec` | `codec.ErrCodecNotSupported` |
| `NewProtoBuf` | The error is always `nil` |

`codec.IsSupported(codec.ProtoBuf)` is true, although `New` rejects that type.

`New` returns standard codecs. For buffer reuse, call `NewPool` in the format
package ([buffer reuse](../buffer-reuse/user.md)). For CBOR options, call
[`cbor.NewWithOptions`](../cbor-codec/user.md#decode-strictness).

`New` does not check that `T` suits the format. If the format is chosen at run
time:

- Use a struct or a map for `T`. BSON returns an error for a bare scalar or a
  slice. TOML does not always: for a scalar or a slice of scalars, `Marshal`
  returns invalid TOML and no error.
- Give each field a tag for every format you accept. See `Person` in
  [`examples/main.go`](../../examples/main.go).

## Unsupported types

`codec.ErrCodecNotSupported` is a struct returned by value, with the rejected
type in `CodecType`. Match it with `errors.As`, and match
`factory.ErrUseNewProtoBuf` with `errors.Is`:

```go
c, err := factory.New[User](codec.Type(name))
var unsupported codec.ErrCodecNotSupported
if errors.As(err, &unsupported) {
    return fmt.Errorf("unknown format %q", unsupported.CodecType)
}
if errors.Is(err, factory.ErrUseNewProtoBuf) {
    return errors.New("protobuf needs a generated message type")
}
if err != nil {
    return err
}
```
