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

## Values

`T` can be a scalar, slice, map, struct or pointer. A nil pointer, slice (also `[]byte`) or map encodes as `null`. Decoding `null` sets a pointer, slice or map to nil and leaves a number or a plain struct [unchanged](../codec-interface/user.md#reused-destinations).

A channel, function or complex number without a marshal method returns a `*json.UnsupportedTypeError`, even if it is nil or zero and tagged `omitempty`. Tag such a field `json:"-"`, or `omitzero` if it is always zero. A nil pointer to such a type encodes as `null`.

**Custom methods.** The codec calls `MarshalJSON`, or else `MarshalText`, on a value or a non-nil pointer. Exceptions:

- A nil pointer encodes as `null` without a call. But if a struct field, map value or slice element of an interface type that has the method, such as `json.Marshaler`, holds it, the method is called, and one with a value receiver panics.
- A method with a pointer receiver is skipped without an error on a non-pointer `T`, map value or field of a struct passed by value: a `big.Int` there becomes `{}`. Use a pointer.
- On map keys only the text methods are used. `MarshalText` is not called on a key of a string kind, but `UnmarshalText` is, so such a key can come back changed. A nil pointer key with `MarshalText` becomes `""`.
- `UnmarshalText` accepts only a JSON string. For `null` in a non-pointer, `UnmarshalJSON` is called and `UnmarshalText` is not.

| Value | Result |
|-------|--------|
| Integer or float in `any` | `float64`. Integers above 2^53 can lose precision without an error; decode into an `int64` or `json.Number` |
| `[]byte` or `time.Time` in `any` | `string`: base64, or RFC 3339 |
| Struct or map; slice in `any` | `map[string]any`; `[]any` |
| `time.Time` | Keeps nanoseconds and the offset in whole minutes, not the zone name; compare with `Equal`. Seconds in the offset are dropped, which changes the instant. A year outside 0 to 9999 is an error |
| Number that does not fit an integer field, also `1.0` | `*json.UnmarshalTypeError`; that field is unchanged, other fields are still decoded |
| NaN or an infinity | `*json.UnsupportedValueError` |
| Invalid UTF-8 in a string | Each bad byte becomes U+FFFD, without an error, in both directions |
| `<`, `>` and `&` in a string, key or `MarshalJSON` output | Written as `\u003c`, `\u003e` and `\u0026`; decoding restores them |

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
