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

## Performance

Sample figures; run `make bench-bson` for your hardware.

| Operation | Time | Memory | Allocs |
|-----------|------|--------|--------|
| Marshal | 1,191 ns/op | 162 B/op | 2 |
| Unmarshal | 1,785 ns/op | 289 B/op | 12 |

## Notes

- Uses `go.mongodb.org/mongo-driver/bson` (driver v1)
- MongoDB-specific types such as `ObjectID` and `Timestamp` come from the driver's `bson/primitive` package
