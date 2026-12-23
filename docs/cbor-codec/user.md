# CBOR Codec

> **Status: REFERENCE** · Last verified: 2026-12-23
> As-built usage of the CBOR codec in `pkg/cbor/`. The code is authoritative.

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

## Performance

Sample figures, first published in December 2025; run `make bench-cbor` for your hardware.

| Operation | Time | Memory | Allocs |
|-----------|------|--------|--------|
| Marshal | 668 ns/op | 144 B/op | 2 |
| Unmarshal | 792 ns/op | 24 B/op | 2 |

## Notes

- Uses `github.com/fxamacker/cbor/v2`
