# go-codec documentation

> **Status: REFERENCE** · Last verified: 2026-12-23
> Index of the guides in this directory. The code is authoritative.

- [Specification](SPEC.md): every feature, its requirements and its status
- [codec-interface](codec-interface/user.md): interfaces, stream behavior, codec types and troubleshooting
- [codec-registry](codec-registry/user.md): which codecs a program has registered (`supported.go`)
- [codec-factory](codec-factory/user.md): choosing a codec at run time (`pkg/factory`)
- [buffer-reuse](buffer-reuse/user.md): encoding into your own buffer (`NewPool`, `pkg/pool`)
- [bson-codec](bson-codec/user.md): BSON codec (`pkg/bson`)
- [cbor-codec](cbor-codec/user.md): CBOR codec, including strict decode options (`pkg/cbor`)
- [json-codec](json-codec/user.md): JSON codec and buffer reuse (`pkg/json`)
- [msgpack-codec](msgpack-codec/user.md): MessagePack codec and buffer reuse (`pkg/msgpack`)
- [protobuf-codec](protobuf-codec/user.md): Protocol Buffers codec (`pkg/protobuf`)
- [toml-codec](toml-codec/user.md): TOML codec (`pkg/toml`)
- [yaml-codec](yaml-codec/user.md): YAML codec (`pkg/yaml`)
