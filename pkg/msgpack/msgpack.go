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
// It returns an error if it has to encode a channel, a function or a complex number.
// Fields that it skips, such as those that are unexported or tagged `msgpack:"-"`, are
// left out without an error, but omitempty does not skip a nil channel or function.
// A type with an EncodeMsgpack, MarshalBinary or MarshalText method encodes as that
// method decides, and a nil channel or function of such a type encodes as nil.
func (c *Codec[T]) Encode(w io.Writer, data T) error {
	encoder := msgpack.NewEncoder(w)
	return encoder.Encode(data)
}

// Decode deserializes MessagePack data from the reader into the provided type.
// It decodes one value and does not check what follows it. It returns io.EOF if
// the reader is empty, and can also return io.EOF for truncated input.
//
// If the reader is also an io.ByteScanner, such as *bytes.Buffer or *bufio.Reader,
// Decode does not read past the value, so a second call decodes the next one. With
// any other reader, a call can read ahead, and those bytes are lost.
func (c *Codec[T]) Decode(r io.Reader, data *T) error {
	decoder := msgpack.NewDecoder(r)
	return decoder.Decode(data)
}

// Marshal serializes the given data to MessagePack bytes.
// It returns an error if it has to encode a channel, a function or a complex number.
// Fields that it skips, such as those that are unexported or tagged `msgpack:"-"`, are
// left out without an error, but omitempty does not skip a nil channel or function.
// A type with an EncodeMsgpack, MarshalBinary or MarshalText method encodes as that
// method decides, and a nil channel or function of such a type encodes as nil.
func (c *Codec[T]) Marshal(data T) ([]byte, error) {
	return msgpack.Marshal(data)
}

// Unmarshal deserializes MessagePack bytes into the provided type.
// It decodes the first value and ignores any bytes after it. It returns io.EOF
// if data is empty, and can also return io.EOF for truncated input.
func (c *Codec[T]) Unmarshal(data []byte, v *T) error {
	return msgpack.Unmarshal(data, v)
}
