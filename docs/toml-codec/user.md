# TOML Codec

> **Status: NORMATIVE** · Last verified: 2026-12-27
> Usage of the TOML codec in `pkg/toml/`. A difference between this guide and the code is a defect.

TOML (Tom's Obvious, Minimal Language) is a configuration file format.

## Import

```go
import "github.com/jeremyhahn/go-codec/pkg/toml"
```

Importing the package [registers](../codec-registry/user.md) `codec.TOML`.

## Usage

```go
c := toml.New[Config]()

data, err := c.Marshal(cfg)
if err != nil {
    return err
}

var result Config
err = c.Unmarshal(data, &result)
```

A TOML document is a table, so use a struct or a map for `T`. For a bare
scalar or a slice of scalars, `Marshal` returns invalid TOML and no error.
If `T` is an interface type such as `any`, a nil value makes `Marshal` and
`Encode` panic.

TOML integers are decoded as `int64`. `Marshal` writes a larger `uint64`
without an error, but `Unmarshal` then returns an out-of-range error.

`Decode` reads until EOF. See [stream behavior](../codec-interface/user.md#stream-behavior).

## Struct Tags

Use the `toml` tag to control field names:

```go
type Config struct {
    Database DatabaseConfig `toml:"database"`
    Server   ServerConfig   `toml:"server"`
}

type DatabaseConfig struct {
    Host string `toml:"host"`
    Port int    `toml:"port"`
}

type ServerConfig struct {
    Listen string `toml:"listen"`
}
```

## Values

| Go value | Result of `Marshal` |
|----------|---------------------|
| Channel, function or complex number, even nil or zero | Error, also with `omitempty` or `omitzero`. A field tagged `toml:"-"` or a nil pointer to such a type is skipped |
| Nil pointer, map, slice or interface in a struct field or map value | Left out |
| Nil pointer, map, slice or interface as a slice element | Error |
| Non-nil map whose key type is not a string kind | Error, even if the map is empty, unless `omitempty` leaves it out |
| Slice of mixed types, such as `[]any{1, "a"}` | A mixed array |
| String or map key with invalid UTF-8 | Written unchanged with no error; `Unmarshal` then returns an error |

**Custom methods.** `Marshal` calls `MarshalTOML`, or else `MarshalText`, on a value or a non-nil pointer, but not on a map key or on a nil pointer inside `T`. If `T` itself is a nil pointer, the method is called, and one with a value receiver panics. The output of `MarshalTOML` is written unchecked. A method with a pointer receiver is skipped without an error where Go cannot take the address, such as a field of a struct passed by value. `Unmarshal` calls `UnmarshalTOML`, or else `UnmarshalText`, on a field; `UnmarshalText` accepts strings, numbers, booleans and times, not tables or arrays.

**Top-level values.** A nil map, or a nil pointer to a struct without a marshal method, gives an empty document. A non-empty slice of maps, or of structs without a marshal method, is an error. A struct with a `MarshalText` method is written as a bare string, which is not valid TOML. `Unmarshal` into a scalar or a slice returns an error.

**Decoding into `any`.** An integer becomes `int64`, a float `float64`, a date or time `time.Time`, a table `map[string]any`, an array `[]any`, and an array written with `[[name]]` headers `[]map[string]any`. A `[]byte` is written as an array of integers, so it becomes `[]any`; a `time.Duration` is written as a string such as `"1s"`.

**Integers.** One that does not fit the destination is an error, except that a negative integer decoded into a `uint64`, or a 64-bit `uint`, wraps around without an error.

**Times.** `time.Time` keeps its nanoseconds and its offset in whole minutes. The zone name is not written, and seconds in the offset are dropped, which changes the instant. TOML's local dates and times are read with the UTC offset the machine has now, not the one on that date. Encoded again from a `time.Time` field, they become date-times with an offset. From `any`, they stay local but can shift by the machine's offset.

## Performance

Sample figures; run `make bench-toml` for your hardware.

| Operation | Time | Memory | Allocs |
|-----------|------|--------|--------|
| Marshal | 16,745 ns/op | 5,378 B/op | 52 |
| Unmarshal | 23,415 ns/op | 4,327 B/op | 59 |

## Notes

- Uses `github.com/BurntSushi/toml`
- Suited to configuration files, not high-throughput serialization
