# BSON Codec

> **Status: REFERENCE** · Last verified: 2026-12-23
> As-built usage of the BSON codec in `pkg/bson/`. The code is authoritative.

BSON (Binary JSON) is the binary format used by MongoDB.

## Import

```go
import "github.com/jeremyhahn/go-codec/pkg/bson"
```

Importing the package [registers](../codec-interface/user.md#registration) `codec.BSON`.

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

`T` must encode to a BSON document: use a struct or a map, not a bare scalar.

`Decode` reads until EOF. See [stream behavior](../codec-interface/user.md#stream-behavior).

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

Sample figures, first published in December 2025; run `make bench-bson` for your hardware.

| Operation | Time | Memory | Allocs |
|-----------|------|--------|--------|
| Marshal | 1,191 ns/op | 162 B/op | 2 |
| Unmarshal | 1,785 ns/op | 289 B/op | 12 |

## Notes

- Uses `go.mongodb.org/mongo-driver/bson` (driver v1)
- MongoDB-specific types such as `ObjectID` and `Timestamp` come from the driver's `bson/primitive` package
