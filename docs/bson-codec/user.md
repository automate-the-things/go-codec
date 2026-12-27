# BSON Codec

> **Status: NORMATIVE** · Last verified: 2026-12-27
> Usage of the BSON codec in `pkg/bson/`. A difference between this guide and the code is a defect.

BSON (Binary JSON) is the binary format used by MongoDB.

## Import

```go
import "github.com/jeremyhahn/go-codec/pkg/bson"
```

Importing the package [registers](../codec-registry/user.md) `codec.BSON`.

## Usage

```go
c := bson.New[Document]()

data, err := c.Marshal(doc)
if err != nil {
    return err
}

var result Document
err = c.Unmarshal(data, &result)
```

`T` must encode to a BSON document: use a struct, a
map or the driver's `bson.D`, not a bare scalar or a slice.

The input must be exactly one document: both `Unmarshal` and `Decode` return an
error if bytes follow it. The exception is a `T` that is the driver's `bson.Raw`
or implements its `bson.Unmarshaler`: the extra bytes are dropped without an
error. `Decode` reads until EOF. See [stream behavior](../codec-interface/user.md#stream-behavior).

## Struct Tags

Use the `bson` tag to control field names. Without a tag, the name is the
field name in lower case.

```go
type Document struct {
    ID        string   `bson:"_id"`
    Name      string   `bson:"name"`
    CreatedAt int64    `bson:"created_at"`
    Tags      []string `bson:"tags,omitempty"`
}
```

## Values

`T` can also be a pointer to a document type, or `any` that holds one. A nil map encodes as an empty document. A nil `bson.D`, or a nil pointer to a type without `MarshalBSON`, returns an error, as other [unsupported types](#usage) do.

A channel, function or complex number without `MarshalBSON` or `MarshalBSONValue` returns an error, even if it is nil or zero and tagged `omitempty`. Tag such a field `bson:"-"`. A nil pointer to such a type encodes as `null`.

**Custom methods.** The codec calls `MarshalBSONValue`, or else `MarshalBSON`, on a value or a non-nil pointer. As `T` itself, a type with `MarshalBSONValue` needs `MarshalBSON` too. Exceptions:

- A nil pointer in a field, map or slice encodes as `null` if the method has a value receiver. A pointer receiver is called with nil, so it must handle that. A value receiver panics if the nil pointer is `T` itself and has `MarshalBSON`, or is in a field, map or slice whose value type is `bson.Marshaler` or `bson.ValueMarshaler`.
- A method with a pointer receiver is skipped without an error on a non-pointer `T`, map value or field of a struct passed by value. Use a pointer.
- `UnmarshalBSONValue` and `UnmarshalBSON` are also called for `null` in a non-pointer field; a pointer field is set to nil without a call.
- `MarshalText` and `UnmarshalText` are used only for map keys: a `big.Int` value becomes `{}` without an error. `MarshalText` is not called on a key of a string kind, but `UnmarshalText` is, so such a key can come back changed. A nil pointer key with `MarshalText` becomes `""`.

| Value | Result |
|-------|--------|
| Integer in `any` | `int32` for `int8`, `int16`, `int32`, `uint8`, `uint16` and an `int` that fits; otherwise `int64` |
| Float; `[]byte`; slice in `any` | `float64`; `primitive.Binary`; `bson.A` |
| Document in `any` | `bson.D`, but inside a `map[string]any` or `bson.M` that same map type |
| `time.Time` | Rounded down to the millisecond and decoded in UTC. In `any`, a `primitive.DateTime` |
| Unsigned integer above `math.MaxInt64` | Encoding returns an error |
| Number that does not fit its field, or a fraction in an integer field | Error; later fields are not decoded. A `float32` field also refuses a double it cannot hold exactly, such as `0.1`. But 2^63 as a double becomes the minimum value in an `int64` field |
| Map key | A string or integer kind, or a type with `MarshalText`; not `any`, a float or a bool. A pointer key can be encoded but not decoded. A key that contains a zero byte is an error |
| Key order | A map is written in random order, so its bytes can differ between calls; `bson.D` and structs keep their order |

## Performance

Sample figures; run `make bench-bson` for your hardware.

| Operation | Time | Memory | Allocs |
|-----------|------|--------|--------|
| Marshal | 1,191 ns/op | 162 B/op | 2 |
| Unmarshal | 1,785 ns/op | 289 B/op | 12 |

## Notes

- Uses `go.mongodb.org/mongo-driver/bson` (driver v1)
- MongoDB-specific types such as `ObjectID` and `Timestamp` come from the driver's `bson/primitive` package
