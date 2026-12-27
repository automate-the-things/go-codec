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
