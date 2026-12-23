# YAML Codec

> **Status: REFERENCE** · Last verified: 2026-12-23
> As-built usage of the YAML codec in `pkg/yaml/`. The code is authoritative.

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

## Performance

Sample figures, first published in December 2025; run `make bench-yaml` for your hardware.

| Operation | Time | Memory | Allocs |
|-----------|------|--------|--------|
| Marshal | 20,104 ns/op | 7,056 B/op | 37 |
| Unmarshal | 31,589 ns/op | 9,264 B/op | 94 |

## Notes

- Uses `gopkg.in/yaml.v3`
- Suited to configuration files and human-edited data, not high-throughput serialization
- Comments in the input are not kept when a value is decoded and encoded again. Using the library's `Node` type as `T` does not help: a document decoded into it cannot be encoded again
- `Marshal` and `Encode` panic if a value contains a type YAML cannot represent, such as a channel or a function
