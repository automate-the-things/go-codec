// Package protobuf encodes and decodes Protocol Buffers with google.golang.org/protobuf.
// Importing it registers codec.ProtoBuf.
package protobuf

import (
	"io"

	codec "github.com/jeremyhahn/go-codec"
	"google.golang.org/protobuf/proto"
)

func init() {
	codec.RegisterCodec(codec.ProtoBuf)
}

// ProtoMessage is the constraint on T in this package. The Protocol Buffers
// runtime can encode and decode only values that implement proto.Message, so the
// constraint makes any other T a compile-time error.
type ProtoMessage interface {
	proto.Message
}

// Codec implements the codec.Codec interface for Protocol Buffers serialization.
type Codec[T ProtoMessage] struct{}

// New creates a new Protocol Buffers codec.
func New[T ProtoMessage]() *Codec[T] {
	return &Codec[T]{}
}

// Encode serializes the given data to the writer using Protocol Buffers.
func (c *Codec[T]) Encode(w io.Writer, data T) error {
	bytes, err := proto.Marshal(data)
	if err == nil {
		_, err = w.Write(bytes)
	}
	return err
}

// Decode deserializes Protocol Buffers data from the reader into the provided type.
func (c *Codec[T]) Decode(r io.Reader, data *T) error {
	bytes, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	return proto.Unmarshal(bytes, *data)
}

// Marshal serializes the given data to Protocol Buffers bytes.
func (c *Codec[T]) Marshal(data T) ([]byte, error) {
	return proto.Marshal(data)
}

// Unmarshal deserializes Protocol Buffers bytes into the provided type.
func (c *Codec[T]) Unmarshal(data []byte, v *T) error {
	return proto.Unmarshal(data, *v)
}
