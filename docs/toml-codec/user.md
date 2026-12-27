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

## Performance

Sample figures; run `make bench-toml` for your hardware.

| Operation | Time | Memory | Allocs |
|-----------|------|--------|--------|
| Marshal | 16,745 ns/op | 5,378 B/op | 52 |
| Unmarshal | 23,415 ns/op | 4,327 B/op | 59 |

## Notes

- Uses `github.com/BurntSushi/toml`
- Suited to configuration files, not high-throughput serialization
