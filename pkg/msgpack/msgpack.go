// Package msgpack encodes and decodes MessagePack with github.com/vmihailenco/msgpack/v5.
// Importing it registers codec.MsgPack.
package msgpack

import (
	"io"

	codec "github.com/jeremyhahn/go-codec"
	"github.com/vmihailenco/msgpack/v5"
)

func init() {
	codec.RegisterCodec(codec.MsgPack)
}

// Codec implements the codec.Codec interface for MessagePack serialization.
type Codec[T any] struct{}

// New creates a new MessagePack codec.
func New[T any]() *Codec[T] {
	return &Codec[T]{}
}

// Encode serializes the given data to the writer using MessagePack.
func (c *Codec[T]) Encode(w io.Writer, data T) error {
	encoder := msgpack.NewEncoder(w)
	return encoder.Encode(data)
}

// Decode deserializes MessagePack data from the reader into the provided type.
// It decodes one value and does not check what follows it. It returns io.EOF if
// the reader is empty, and can also return io.EOF for truncated input.
//
// A second call on the same reader decodes the next value only if the reader is
// also an io.ByteScanner, such as *bytes.Buffer or *bufio.Reader. With any other
// reader, each call buffers input past its value and then drops it.
func (c *Codec[T]) Decode(r io.Reader, data *T) error {
	decoder := msgpack.NewDecoder(r)
	return decoder.Decode(data)
}

// Marshal serializes the given data to MessagePack bytes.
func (c *Codec[T]) Marshal(data T) ([]byte, error) {
	return msgpack.Marshal(data)
}

// Unmarshal deserializes MessagePack bytes into the provided type.
// It decodes the first value and ignores any bytes after it. It returns io.EOF
// if data is empty, and can also return io.EOF for truncated input.
func (c *Codec[T]) Unmarshal(data []byte, v *T) error {
	return msgpack.Unmarshal(data, v)
}
