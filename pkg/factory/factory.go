// Package factory is the "every codec" convenience import: it constructs any
// codec by its codec.Type. Importing it links and registers all seven codec
// packages (json, yaml, toml, msgpack, bson, cbor and protobuf), together with
// their third-party dependencies. A program that needs only some formats
// should import those codec packages directly (for example
// github.com/jeremyhahn/go-codec/pkg/json) instead, and links only those.
package factory

import (
	"errors"

	"github.com/jeremyhahn/go-codec"
	bsoncodec "github.com/jeremyhahn/go-codec/pkg/bson"
	cborcodec "github.com/jeremyhahn/go-codec/pkg/cbor"
	jsoncodec "github.com/jeremyhahn/go-codec/pkg/json"
	msgpackcodec "github.com/jeremyhahn/go-codec/pkg/msgpack"
	protobufcodec "github.com/jeremyhahn/go-codec/pkg/protobuf"
	tomlcodec "github.com/jeremyhahn/go-codec/pkg/toml"
	yamlcodec "github.com/jeremyhahn/go-codec/pkg/yaml"
)

// ErrUseNewProtoBuf is returned by New for codec.ProtoBuf, whose codec needs a
// type that implements proto.Message.
var ErrUseNewProtoBuf = errors.New("factory: use NewProtoBuf for Protocol Buffers")

// New creates a new codec of the specified type.
//
// It returns codec.ErrCodecNotSupported if the type is not registered, or if it
// is registered but is not one of the formats this package builds. It returns
// ErrUseNewProtoBuf for codec.ProtoBuf; call NewProtoBuf instead.
//
// codec.IsSupported reports whether a type is registered, and
// codec.SupportedCodecs lists the registered types.
func New[T any](codecType codec.Type) (codec.Codec[T], error) {
	// Reject types no codec package registered (unknown types).
	if !codec.IsSupported(codecType) {
		return nil, codec.ErrCodecNotSupported{CodecType: codecType}
	}

	switch codecType {
	case codec.JSON:
		return jsoncodec.New[T](), nil
	case codec.YAML:
		return yamlcodec.New[T](), nil
	case codec.TOML:
		return tomlcodec.New[T](), nil
	case codec.MsgPack:
		return msgpackcodec.New[T](), nil
	case codec.BSON:
		return bsoncodec.New[T](), nil
	case codec.CBOR:
		return cborcodec.New[T](), nil
	case codec.ProtoBuf:
		return nil, ErrUseNewProtoBuf
	default:
		return nil, codec.ErrCodecNotSupported{CodecType: codecType}
	}
}

// NewProtoBuf creates a new Protocol Buffers codec.
// T must be a protobuf-generated type that implements proto.Message.
// Importing this package registers the protobuf codec, so the error is always
// nil; the error return is kept for API compatibility.
func NewProtoBuf[T protobufcodec.ProtoMessage]() (codec.Codec[T], error) {
	return protobufcodec.New[T](), nil
}
