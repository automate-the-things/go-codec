# Protocol Buffers Codec

> **Status: NORMATIVE** · Last verified: 2026-12-27
> Usage of the Protocol Buffers codec in `pkg/protobuf/`. A difference between this guide and the code is a defect.

Protocol Buffers (protobuf) is Google's binary serialization format.

## Import

```go
import "github.com/jeremyhahn/go-codec/pkg/protobuf"
```

Importing the package [registers](../codec-registry/user.md) `codec.ProtoBuf`.

## Usage

Protocol Buffers requires generated code from `.proto` files:

**1. Create a .proto file:**

```protobuf
syntax = "proto3";
package myapp;
option go_package = "example.com/myapp;myapp";

message User {
  int64 id = 1;
  string name = 2;
  string email = 3;
}
```

**2. Generate Go code** (needs `protoc` and `protoc-gen-go`):

```bash
protoc --go_out=. --go_opt=paths=source_relative user.proto
```

**3. Use the codec.** The type parameter is the message pointer type:

```go
c := protobuf.New[*User]()

user := &User{Id: 1, Name: "John", Email: "john@example.com"}

data, err := c.Marshal(user)
if err != nil {
    return err
}

result := &User{} // must be non-nil: Unmarshal fills the message it points to
err = c.Unmarshal(data, &result)
```

`Unmarshal` and `Decode` do not allocate the message, so a nil `*User` is not a
valid destination: both methods panic. Both clear the message before they fill
it. A nil message encodes as empty output, without an error, unless its type has
a proto2 `required` field: then encoding returns an error.

`Decode` reads until EOF. Protobuf data has no end marker, so several messages
written one after another decode as one merged message, without an error. See [stream behavior](../codec-interface/user.md#stream-behavior).

`T` must satisfy `protobuf.ProtoMessage`, a constraint that embeds
`proto.Message`.

## Values

| Value | Result |
|-------|--------|
| Zero value in an `optional` or `oneof` field | Written; after decoding, the field is set |
| Zero value in any other proto3 scalar field | Not written |
| Empty, non-nil slice or map in a `repeated`, `map` or plain proto3 `bytes` field | Not written; nil after decoding |
| Nil message in a repeated field or as a map value | An empty, non-nil message after decoding |
| Enum number that the `.proto` file does not define | Kept in the field, without an error |
| Unset proto2 `required` field, also in a nested message | Error from all four methods |
| Invalid UTF-8 in a `string` field | proto3: error from all four methods. proto2: kept, without an error |
| Integer too large for an `int32` or `uint32` field | Decoding keeps the low 32 bits, without an error: 4294967301 becomes 5 |

- When `Marshal` returns an error, the bytes it returns can be non-empty. Do not
  use them. A failed `Unmarshal` can leave the message partly filled.
- For a time, use `google.protobuf.Timestamp`. It keeps nanoseconds but not the
  zone: `AsTime` returns UTC, and 1970-01-01 for an unset field. An out-of-range
  timestamp is encoded without an error; check it with `CheckValid`.
- `Marshal`, `MarshalBinary`, `MarshalJSON` and `MarshalText` methods that you
  add to a generated type are not called.
- Do not compare or hash encoded bytes. Two calls can write the entries of one
  map in different orders, and the library does not promise
  [stable output](https://pkg.go.dev/google.golang.org/protobuf/proto#MarshalOptions) over time.

## Factory

`factory.NewProtoBuf[*User]()` (`pkg/factory/factory.go`) returns the same
codec as `(codec.Codec[*User], error)`. The error is always nil.
`factory.New` rejects `codec.ProtoBuf` with `factory.ErrUseNewProtoBuf`; use `NewProtoBuf`. See the
[factory guide](../codec-factory/user.md).

A runnable program is in [`examples/protobuf`](../../examples/protobuf/main.go).

## Performance

Sample figures; run `make bench-protobuf` for your hardware. The benchmark
message has three fields; the other formats' benchmarks use a five-field struct.

| Operation | Time | Memory | Allocs |
|-----------|------|--------|--------|
| Marshal | 219 ns/op | 32 B/op | 1 |
| Unmarshal | 245 ns/op | 24 B/op | 2 |

## Notes

- Uses `google.golang.org/protobuf`
