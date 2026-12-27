# CBOR Codec

> **Status: NORMATIVE** · Last verified: 2026-12-27
> Usage of the CBOR codec in `pkg/cbor/`. A difference between this guide and the code is a defect.

CBOR (Concise Binary Object Representation, RFC 8949) is a compact binary data
format.

## Import

```go
import "github.com/jeremyhahn/go-codec/pkg/cbor"
```

Importing the package [registers](../codec-registry/user.md) `codec.CBOR`.

## Usage

```go
c := cbor.New[Message]()

data, err := c.Marshal(msg)
if err != nil {
    return err
}

var result Message
err = c.Unmarshal(data, &result)
```

`Unmarshal` rejects input with bytes after the first data item. `Decode` does
not check for them. See [stream behavior](../codec-interface/user.md#stream-behavior).

By default, decoding refuses more than 32 nested levels, 131072 array elements
or 131072 map pairs.

## Decode strictness

`New` uses fxamacker/cbor's default options, which are lenient: a duplicate
map key is accepted without error, and which value is retained depends on the
destination type; indefinite-length items and tags are accepted. For
attacker-controlled input, such as evidence inside a peer-supplied
certificate, build the codec from explicit options:

```go
func NewWithOptions[T any](dec cbor.DecOptions, enc cbor.EncOptions) (*Codec[T], error)
```

`DecOptions` and `EncOptions` are the types from
`github.com/fxamacker/cbor/v2`. Import it under another name, because both
packages are called `cbor`:

```go
import fxcbor "github.com/fxamacker/cbor/v2"

c, err := cbor.NewWithOptions[Claims](fxcbor.DecOptions{
    DupMapKey:       fxcbor.DupMapKeyEnforcedAPF, // refuse duplicate keys
    IndefLength:     fxcbor.IndefLengthForbidden, // reject indefinite-length items
    TagsMd:          fxcbor.TagsForbidden,        // where the container identifies the content
    UTF8:            fxcbor.UTF8RejectInvalid,    // also the default
    MaxNestedLevels: 16,                          // 4 to 65535; the default is 32
}, fxcbor.CoreDetEncOptions())
if err != nil {
    return err // *cbor.OptionsError
}
```

The options apply to all four codec methods. They are checked once, at
construction: invalid options return an error and a nil codec.

These options do not enforce canonical (deterministic) input: a value with a
non-shortest encoding, such as integer 1 as `18 01` instead of `01`, is still
accepted. `CoreDetEncOptions` governs only what this codec encodes, not what it
accepts. A signature must be verified over the received bytes, not over a
re-encoding of the decoded value. With `DupMapKeyEnforcedAPF`, a
`*fxcbor.DupMapKeyError` may leave the destination partially filled; discard
it on error.

### Option errors

`NewWithOptions` returns a `*cbor.OptionsError`:

| Member | Meaning |
|--------|---------|
| `Mode` | `"decode"` or `"encode"`: which options were invalid |
| `Err` | The cause from fxamacker/cbor; also returned by `Unwrap` |

`errors.Is(err, cbor.ErrInvalidOptions)` is true for every `*OptionsError`.

## Struct Tags

Use the `cbor` tag to control field names:

```go
type Message struct {
    Version int    `cbor:"v"`
    Type    string `cbor:"t"`
    Payload []byte `cbor:"p"`
}
```

## Values

`T` can be a scalar, a slice, a map or a pointer, not only a struct. A nil pointer encodes as null, and so does a nil slice or map whose type has no encode method.

Channels, functions, complex numbers and `uintptr` return a `*fxcbor.UnsupportedTypeError`, even when nil. So does a struct with an exported field of such a type, even with `omitempty`; tag the field `cbor:"-"`. Such a type is accepted if it has `MarshalCBOR` or `MarshalBinary`; by default it causes a panic if it has only `MarshalText`.

| Method | Called by default |
|--------|-------------------|
| `MarshalCBOR`, `UnmarshalCBOR` | Yes; preferred over the binary methods |
| `MarshalBinary`, `UnmarshalBinary` | Yes, as a byte string; `BinaryMarshaler` and `BinaryUnmarshaler` turn them off |
| `MarshalText`, `UnmarshalText` | No; `TextMarshaler` and `TextUnmarshaler` turn them on. `big.Float` has only these and encodes as an empty map, without an error |

These methods also apply to map keys, and pointer-receiver encode methods to non-pointer values. No method is called on a nil pointer. Decoding null into a non-pointer calls `UnmarshalCBOR` but not `UnmarshalBinary`.

| Value | Behavior by default | Option |
|-------|---------------------|--------|
| Integer in `any` | `uint64`, or `int64` if negative; `big.Int` if it fits neither | `IntDec` |
| Float in `any` | `float64`, also from a `float32` | |
| Map or struct in `any` | `map[any]any` at every level, even inside a `map[string]any` | `DefaultMapType` |
| `time.Time` | Encodes as whole Unix seconds; decodes in the local zone, or as an integer in `any`. The zero time encodes as null | `Time: fxcbor.TimeRFC3339Nano` keeps nanoseconds and the zone offset; with `TimeTag: fxcbor.EncTagRequired`, `any` holds a `time.Time` |
| Integer too large for its destination | `*fxcbor.UnmarshalTypeError`; other fields are still decoded | |
| Map key order | Varies between calls | `Sort`, or `CoreDetEncOptions` |
| Invalid UTF-8 in a string | Encodes without an error; decoding returns an error | `UTF8` (decoding only) |

## Performance

Sample figures; run `make bench-cbor` for your hardware.

| Operation | Time | Memory | Allocs |
|-----------|------|--------|--------|
| Marshal | 668 ns/op | 144 B/op | 2 |
| Unmarshal | 792 ns/op | 24 B/op | 2 |

## Notes

- Uses `github.com/fxamacker/cbor/v2`
