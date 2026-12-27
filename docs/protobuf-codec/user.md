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
it. A nil message encodes as empty output, without an error.

`Decode` reads until EOF. Protobuf data has no end marker, so several messages
written one after another decode as one merged message, without an error. See [stream behavior](../codec-interface/user.md#stream-behavior).

`T` must satisfy `protobuf.ProtoMessage`, a constraint that embeds
`proto.Message`.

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
