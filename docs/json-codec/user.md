# JSON Codec

> **Status: NORMATIVE** · Last verified: 2026-12-27
> Usage of the JSON codec in `pkg/json/`. A difference between this guide and the code is a defect.

JSON (JavaScript Object Notation) is a lightweight text-based data format.

## Import

```go
import "github.com/jeremyhahn/go-codec/pkg/json"
```

Importing the package [registers](../codec-registry/user.md) `codec.JSON`.

## Usage

```go
c := json.New[User]()

data, err := c.Marshal(user)
if err != nil {
    return err
}

var result User
err = c.Unmarshal(data, &result)
```

`Encode` writes a newline after the value; `Marshal` does not. `Decode` reads
one value, may buffer past it and does not check what follows; `Unmarshal`
rejects input with anything but white space after the value. See [stream behavior](../codec-interface/user.md#stream-behavior).

## Struct Tags

Use the `json` tag to control field names and behavior:

```go
type User struct {
    ID       int    `json:"id"`
    Name     string `json:"name"`
    Email    string `json:"email,omitempty"` // omit if empty
    Internal string `json:"-"`               // skip field
}
```

## Buffer Reuse

`json.NewPool[T]()` returns a `*json.OptimizedCodec[T]`: the standard codec
plus `MarshalTo`, `AppendMarshal` and `UnmarshalFrom`.

```go
c := json.NewPool[User]()
buf := make([]byte, 0, 1024)

out, err := c.MarshalTo(buf, user)      // overwrites buf
out, err = c.AppendMarshal(out, user2)  // appends, with no separator

var result User
err = c.UnmarshalFrom(data, &result, nil) // the scratch argument is ignored
```

No newline is added by `MarshalTo` or `AppendMarshal`. `UnmarshalFrom` does the
same work as `Unmarshal`; a scratch buffer has no effect. The buffer rules and a
loop example are in [buffer reuse](../buffer-reuse/user.md).

## Performance

Sample figures; run `make bench-json` for your hardware.

| Operation | Time | Memory | Allocs |
|-----------|------|--------|--------|
| Marshal | 1,063 ns/op | 224 B/op | 3 |
| Unmarshal | 1,173 ns/op | 0 B/op | 0 |
| MarshalTo (reuse) | 923 ns/op | 128 B/op | 2 |

## Notes

- Uses Go's standard `encoding/json` package
