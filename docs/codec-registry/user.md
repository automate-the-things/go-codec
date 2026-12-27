# Codec registry

> **Status: NORMATIVE** · Last verified: 2026-12-27
> Usage of the codec registry in the root package `codec` (`supported.go`). A difference between this guide and the code is a defect.

A format package registers its type in `init()`, so a type is registered when
the program imports its package, directly or through another package. The root
package registers nothing.

| Function | Purpose |
|----------|---------|
| `codec.SupportedCodecs() []codec.Type` | Registered types, sorted by name |
| `codec.IsSupported(t codec.Type) bool` | Whether `t` is registered |
| `codec.RegisterCodec(t codec.Type)` | Marks `t` as registered; called by the format packages |

All three are safe for concurrent use. `RegisterCodec` records only the name:
it does not make [`factory.New`](../codec-factory/user.md) able to build a custom type.

These functions return no error. `factory.New` returns
[`codec.ErrCodecNotSupported`](../codec-factory/user.md#unsupported-types) for a
type that is not registered and for a registered custom type.

```go
import (
    "github.com/jeremyhahn/go-codec"
    _ "github.com/jeremyhahn/go-codec/pkg/json" // registers codec.JSON
)

if codec.IsSupported(codec.JSON) {
    // pkg/json is linked into this program
}
```

The type constants are listed under
[codec types](../codec-interface/user.md#codec-types).
