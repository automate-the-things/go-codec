// Package json encodes and decodes JSON with encoding/json.
// Importing it registers codec.JSON.
package json

import (
	"encoding/json"
	"io"

	codec "github.com/jeremyhahn/go-codec"
)

func init() {
	codec.RegisterCodec(codec.JSON)
}

// Codec implements the codec.Codec interface for JSON serialization.
type Codec[T any] struct{}

// New creates a new JSON codec.
func New[T any]() *Codec[T] {
	return &Codec[T]{}
}

// Encode serializes the given data to the writer using JSON.
// It writes a newline after the value, which Marshal does not.
//
// It returns an error if it has to encode a channel, a function, a complex number,
// NaN, an infinity or a cyclic value.
// Fields that it skips, such as those that are unexported or tagged `json:"-"`, are
// left out without an error, but omitempty does not skip a nil channel or function.
// A type with a MarshalJSON or MarshalText method encodes as that method decides.
// Invalid UTF-8 in a string is not an error: it is replaced with U+FFFD.
func (c *Codec[T]) Encode(w io.Writer, data T) error {
	encoder := json.NewEncoder(w)
	return encoder.Encode(data)
}

// Decode deserializes JSON data from the reader into the provided type.
// It decodes one value and does not check what follows it. It returns io.EOF if
// the reader is empty.
//
// Each call can buffer input past its value and then drops it, so a second call on
// the same reader can skip values, start inside one, or return io.EOF. Use one
// reader per value, or a json.Decoder from encoding/json for a stream.
func (c *Codec[T]) Decode(r io.Reader, data *T) error {
	decoder := json.NewDecoder(r)
	return decoder.Decode(data)
}

// Marshal serializes the given data to JSON bytes.
// It returns an error if it has to encode a channel, a function, a complex number,
// NaN, an infinity or a cyclic value.
// Fields that it skips, such as those that are unexported or tagged `json:"-"`, are
// left out without an error, but omitempty does not skip a nil channel or function.
// A type with a MarshalJSON or MarshalText method encodes as that method decides.
// Invalid UTF-8 in a string is not an error: it is replaced with U+FFFD.
func (c *Codec[T]) Marshal(data T) ([]byte, error) {
	return json.Marshal(data)
}

// Unmarshal deserializes JSON bytes into the provided type.
// It returns an error if data is empty or if anything but white space follows
// the value.
func (c *Codec[T]) Unmarshal(data []byte, v *T) error {
	return json.Unmarshal(data, v)
}
