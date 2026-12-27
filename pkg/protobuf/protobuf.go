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
// It returns an error if a required field is not set, or if a proto3 string field
// holds invalid UTF-8. A nil message writes nothing and is not an error, unless its
// type has a required field.
func (c *Codec[T]) Encode(w io.Writer, data T) error {
	bytes, err := proto.Marshal(data)
	if err == nil {
		_, err = w.Write(bytes)
	}
	return err
}

// Decode deserializes Protocol Buffers data from the reader into the provided type.
// The message that data points to must not be nil, or Decode panics; it is cleared
// first.
//
// It reads until EOF and decodes the whole input as one message, so messages
// written one after another are merged, without an error if the result is a valid
// message. Empty input is an empty message, so a second call on the same reader
// clears the message. It then returns nil, or an error if the message has a
// required field.
func (c *Codec[T]) Decode(r io.Reader, data *T) error {
	bytes, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	return proto.Unmarshal(bytes, *data)
}

// Marshal serializes the given data to Protocol Buffers bytes.
// It returns an error if a required field is not set, or if a proto3 string field
// holds invalid UTF-8. A nil message returns no bytes and no error, unless its type
// has a required field.
func (c *Codec[T]) Marshal(data T) ([]byte, error) {
	return proto.Marshal(data)
}

// Unmarshal deserializes Protocol Buffers bytes into the provided type.
// The message that v points to must not be nil, or Unmarshal panics; it is cleared
// first. Empty input is an empty message, which is an error if the message has a
// required field.
func (c *Codec[T]) Unmarshal(data []byte, v *T) error {
	return proto.Unmarshal(data, *v)
}
