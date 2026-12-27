// Package codec defines the Codec and OptimizedCodec interfaces and the registry
// of the formats a program has linked. Each package under pkg/ implements one
// format and registers its Type when it is imported.
package codec

import "io"

// Type names a serialization format, for example "json".
type Type string

const (
	// JSON is the Type of the codec in pkg/json.
	JSON Type = "json"
	// YAML is the Type of the codec in pkg/yaml.
	YAML Type = "yaml"
	// TOML is the Type of the codec in pkg/toml.
	TOML Type = "toml"
	// MsgPack is the Type of the codec in pkg/msgpack.
	MsgPack Type = "msgpack"
	// ProtoBuf is the Type of the codec in pkg/protobuf.
	ProtoBuf Type = "protobuf"
	// BSON is the Type of the codec in pkg/bson.
	BSON Type = "bson"
	// CBOR is the Type of the codec in pkg/cbor.
	CBOR Type = "cbor"
)

// Codec defines the interface for encoding and decoding values of type T.
type Codec[T any] interface {
	// Encode serializes the given data to the writer.
	// If it returns an error, w may already hold part of the output.
	Encode(w io.Writer, data T) error

	// Decode deserializes data from the reader into the provided type.
	// It may read past the value it decodes, and the next call does not see
	// those bytes, so give each value its own reader. Whether empty input or
	// trailing data is an error depends on the format.
	//
	// Use a new variable for each value: a reused one can keep earlier data,
	// and after an error it may be partly filled.
	Decode(r io.Reader, data *T) error

	// Marshal serializes the given data to bytes.
	Marshal(data T) ([]byte, error)

	// Unmarshal deserializes bytes into the provided type.
	// Whether empty input or trailing data is an error depends on the format.
	// As with Decode, use a new variable for each value.
	Unmarshal(data []byte, v *T) error
}

// OptimizedCodec extends Codec with methods that can reduce allocations by
// reusing buffers. They do not remove allocations entirely.
type OptimizedCodec[T any] interface {
	Codec[T]

	// MarshalTo marshals data into the provided buffer and returns the used portion.
	// If buf is nil or too small, a new buffer is allocated.
	// The returned slice may be a sub-slice of buf or a newly allocated buffer.
	// Output starts at buf[0] and may use the full capacity of buf, so it
	// overwrites what buf held. On error the returned slice is nil.
	MarshalTo(buf []byte, data T) ([]byte, error)

	// AppendMarshal appends the marshaled data to buf and returns the extended buffer.
	// This allows for efficient concatenation of multiple marshaled values.
	// On error it returns buf unchanged.
	AppendMarshal(buf []byte, data T) ([]byte, error)

	// UnmarshalFrom unmarshals data into v, like Unmarshal.
	// The scratch buffer is ignored; pass nil.
	UnmarshalFrom(data []byte, v *T, scratch []byte) error
}
