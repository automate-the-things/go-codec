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

## Values

`T` can be a scalar, slice, map, struct or pointer; a nil pointer comes back nil.
A channel, function or complex number returns an error, even if it is nil or zero
and tagged `omitempty`. A `uintptr` panics. Tag such a field `msgpack:"-"`.
After an error, `Encode` may already have written part of the value.

If a type has `EncodeMsgpack`, `MarshalMsgpack`, `MarshalBinary` or `MarshalText`
on a value receiver, the codec calls the first it has, in that order, also for map
keys. Decoding does the same with `DecodeMsgpack`, `UnmarshalMsgpack`,
`UnmarshalBinary` and `UnmarshalText`. A nil pointer encodes as nil without a call.
But if an interface value inside `T` holds it, and the interface type has the encode
method, as `msgpack.Marshaler` does, the method is called, and a value receiver panics.
If the encode method has a pointer receiver, as in `big.Int`, a non-pointer `T`, map
value, map key or field of a struct passed by value returns a `non-addressable`
error; use a pointer.

| Encoded | Held by `any` after decoding |
|---------|------------------------------|
| `int`, `uint` | The smallest type that fits: 5 is `int8`, 200 is `uint8`, -200 is `int16` |
| Sized integer, float, `string`, non-nil `[]byte`, `time.Time` | The same type |
| Slice; struct or map with string keys | `[]any`; `map[string]any` |
| Map with integer or `bool` keys | None: an error. Integer keys decode into `map[any]any` |
| `MarshalBinary` or `MarshalText` output | `[]byte`; as a map key, `string` |

- `time.Time` uses the timestamp extension, not its `MarshalBinary`: nanoseconds are kept, the zone becomes local (UTC for the zero time). Other extensions return an error in `any`.
- -1 becomes 255 in a `uint8`; a `uint64` above `math.MaxInt64` turns negative in an `int64` or `float64` ([notes](#notes)). A float in an integer field, or a `float64` in a `float32`, returns an error.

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
