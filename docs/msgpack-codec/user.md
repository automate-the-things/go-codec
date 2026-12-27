# MessagePack Codec

> **Status: NORMATIVE** · Last verified: 2026-12-27
> Usage of the MessagePack codec in `pkg/msgpack/`. A difference between this guide and the code is a defect.

MessagePack is an efficient binary serialization format.

## Import

```go
import "github.com/jeremyhahn/go-codec/pkg/msgpack"
```

Importing the package [registers](../codec-registry/user.md) `codec.MsgPack`.

## Usage

```go
c := msgpack.New[Event]()

data, err := c.Marshal(event)
if err != nil {
    return err
}

var result Event
err = c.Unmarshal(data, &result)
```

`Unmarshal` decodes the first value and ignores any bytes after it. `Decode`
may buffer past the value. See [stream behavior](../codec-interface/user.md#stream-behavior).

## Struct Tags

Use the `msgpack` tag to control field names:

```go
type Event struct {
    ID        int64  `msgpack:"id"`
    Type      string `msgpack:"type"`
    Timestamp int64  `msgpack:"ts"`
    Data      []byte `msgpack:"data,omitempty"`
}
```

## Buffer Reuse

`msgpack.NewPool[T]()` returns a `*msgpack.OptimizedCodec[T]`: the standard
codec plus `MarshalTo`, `AppendMarshal` and `UnmarshalFrom`.

```go
c := msgpack.NewPool[Event]()
buf := make([]byte, 0, 1024)

out, err := c.MarshalTo(buf, event)      // overwrites buf
out, err = c.AppendMarshal(out, event2)  // appends

var result Event
err = c.UnmarshalFrom(data, &result, nil) // the scratch argument is ignored
```

`UnmarshalFrom` decodes the first value in `data` and ignores any bytes after
it, like `Unmarshal`; a scratch buffer has no effect. The buffer rules and a
loop example are in [buffer reuse](../buffer-reuse/user.md).

## Performance

Sample figures; run `make bench-msgpack` for your hardware.

| Operation | Time | Memory | Allocs |
|-----------|------|--------|--------|
| Marshal | 1,062 ns/op | 305 B/op | 4 |
| Unmarshal | 803 ns/op | 72 B/op | 3 |
| MarshalTo (reuse) | 838 ns/op | 176 B/op | 3 |

## Notes

- Uses `github.com/vmihailenco/msgpack/v5`
- Decoding an integer that does not fit the destination type returns no error and
  stores a wrong value: 300 becomes 44 in an `int8`. Use a type that is wide enough.
