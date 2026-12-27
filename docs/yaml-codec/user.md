# YAML Codec

> **Status: NORMATIVE** · Last verified: 2026-12-27
> Usage of the YAML codec in `pkg/yaml/`. A difference between this guide and the code is a defect.

YAML (YAML Ain't Markup Language) is a human-readable data serialization format.

## Import

```go
import "github.com/jeremyhahn/go-codec/pkg/yaml"
```

Importing the package [registers](../codec-registry/user.md) `codec.YAML`.

## Usage

```go
c := yaml.New[Config]()

data, err := c.Marshal(cfg)
if err != nil {
    return err
}

var result Config
err = c.Unmarshal(data, &result)
```

`Unmarshal` and `Decode` read only the first document of a multi-document
input. `Encode` writes no `---` separator, so repeated calls on one writer do
not produce a multi-document stream. See
[stream behavior](../codec-interface/user.md#stream-behavior).

## Struct Tags

Use the `yaml` tag to control field names and behavior. Without a tag, the
name is the field name in lower case.

```go
type Config struct {
    Host     string `yaml:"host"`
    Port     int    `yaml:"port"`
    Debug    bool   `yaml:"debug,omitempty"`
    Internal string `yaml:"-"`
}
```

## Values

`T` can be a scalar, slice, map, struct or pointer. A nil pointer comes back nil; a nil slice or map comes back empty.
A channel, function or complex number [panics](#notes), even if it is nil or zero and tagged `omitempty`. Tag such a field `yaml:"-"`. `Encode` may have written part of the value before the panic.

The codec calls `MarshalYAML`, or `MarshalText` if there is no `MarshalYAML`, also for map keys. If the method has a pointer receiver, it is called only through a pointer: a `big.Int` value is written as `{}` without an error, a `*big.Int` as its digits. A nil pointer is written as `null` without a call. But if an interface value inside `T` holds it, as in `map[string]any`, the method is called, and a value receiver panics; so does a nil `*time.Time` there.
Decoding calls `UnmarshalYAML`, or for a scalar `UnmarshalText`, also for map keys, but neither for `null`.

| Encoded | Held by `any` after decoding |
|---------|------------------------------|
| Integer | `int`, or `uint64` above `math.MaxInt64` |
| Float | `float64`, but `2.0` is written as `2` and becomes `int` |
| `[]byte` | `[]any` of `int`. A `[]byte` field reads that list, but not a `!!binary` value; a `string` field does |
| `time.Time`; `time.Duration` | `time.Time`; `string`, such as `1m30s`. A plain integer in a `time.Duration` field returns an error |
| Struct or map | `map[string]any`, or `map[any]any` if a key is not a string |

- `time.Time` keeps its nanoseconds and its UTC offset in whole minutes, but not a zone name such as `Europe/Paris`.
- An integer that does not fit its field returns an error; the other fields are still decoded. But a 64-bit field accepts some integers outside its range and gets a wrong value, such as 2^64 in a `uint64` or -9223372036854775809 in an `int64`. A fraction in an integer field is cut off without an error, and a number too large for a `float32` becomes infinity.
- Strings such as `yes`, `null`, `1e3` and `2020-01-02` are quoted and come back as strings. Unquoted in the input, `any` holds `yes` and `no` as strings, `null` as nil, `1e3` as `float64` and a date as `time.Time`; a `bool` field reads `yes` and `no`.
- A multi-line string that starts with a space, tab or line break can come back changed or fail to decode.
- NaN and infinities are kept, but a NaN map key loses its value. A repeated key returns an error, unless it is inside a field that `T` does not have; `1` and `"1"` count as the same key.
- A `map[string]V` reads the key `1` as `"1"` and drops a `null` key. The key `<<` is written unquoted, so it decodes as a merge.

## Performance

Sample figures; run `make bench-yaml` for your hardware.

| Operation | Time | Memory | Allocs |
|-----------|------|--------|--------|
| Marshal | 20,104 ns/op | 7,056 B/op | 37 |
| Unmarshal | 31,589 ns/op | 9,264 B/op | 94 |

## Notes

- Uses `gopkg.in/yaml.v3`
- Suited to configuration files and human-edited data, not high-throughput serialization
- Comments in the input are not kept when a value is decoded and encoded again, except in the library's `Node` type. To keep them, decode with `yaml.New[Node]()` and encode a pointer to the result with `yaml.New[*Node]()`; encoding the document as a `Node` value returns an error, and decoding with `yaml.New[*Node]()` loses the data
- `Marshal` and `Encode` panic if a value contains a type YAML cannot represent, such as a channel or a function
- All four methods panic if a struct type has an invalid `yaml` tag, such as an unknown option or a name used by two fields
