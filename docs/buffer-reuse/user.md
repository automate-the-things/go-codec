# Buffer reuse

> **Status: NORMATIVE** · Last verified: 2026-12-27
> Usage of `OptimizedCodec[T]` in `pkg/json/` and `pkg/msgpack/`, and of `pkg/pool/`. A difference between this guide and the code is a defect.

`json.NewPool[T]()` and `msgpack.NewPool[T]()` each return their package's
`*OptimizedCodec[T]`, which implements `codec.OptimizedCodec[T]`. The other
formats have no `NewPool`.

## Methods

| Method | Result | On error |
|--------|--------|----------|
| `MarshalTo` | Overwrites `buf` from index 0 if its capacity is large enough; otherwise returns a new slice | `nil` |
| `AppendMarshal` | Appends to `buf`, like the built-in `append` | `buf`, unchanged |
| `UnmarshalFrom` | Decodes `data` into `v`, like `Unmarshal`; `scratch` is ignored, so pass `nil` | Returns only the error |

- `MarshalTo` checks the capacity of `buf`, not its length, so bytes between the
  two can be overwritten.
- The slice from `MarshalTo` can share memory with `buf`. Finish with it, or
  copy it, before you reuse `buf`.
- Do not share one `buf` between goroutines.
- `MarshalTo` and `AppendMarshal` can reduce allocations but do not remove them.
- `UnmarshalFrom` reuses no buffer. A `scratch` buffer saves no allocations.

## Example

```go
c := json.NewPool[User]()

var buf []byte
for _, user := range users {
    out, err := c.MarshalTo(buf, user)
    if err != nil {
        return err
    }
    if _, err := w.Write(out); err != nil {
        return err
    }
    buf = out // keep the larger buffer if MarshalTo allocated one
}
```

## Buffer pool

Package `pool` (`github.com/jeremyhahn/go-codec/pkg/pool`) is the shared
`bytes.Buffer` pool behind the `OptimizedCodec` types.

| Identifier | Behavior |
|------------|----------|
| `GetBytesBuffer() *bytes.Buffer` | Returns an empty buffer |
| `PutBytesBuffer(buf *bytes.Buffer)` | Resets `buf` and returns it to the pool; ignores `nil` and buffers whose capacity exceeds `Size64K` |
| `Size64K` | 65536 bytes |

```go
buf := pool.GetBytesBuffer()
defer pool.PutBytesBuffer(buf)
```

Do not use the buffer, or a slice from its `Bytes()`, after `PutBytesBuffer`.
