// Package toml encodes and decodes TOML with github.com/BurntSushi/toml.
// Importing it registers codec.TOML.
package toml

import (
	"bytes"
	"io"

	"github.com/BurntSushi/toml"
	codec "github.com/jeremyhahn/go-codec"
)

func init() {
	codec.RegisterCodec(codec.TOML)
}

// Codec implements the codec.Codec interface for TOML serialization.
type Codec[T any] struct{}

// New creates a new TOML codec.
func New[T any]() *Codec[T] {
	return &Codec[T]{}
}

// Encode serializes the given data to the writer using TOML.
// A TOML document is a table, so T must be a struct or a map: a bare scalar or a
// slice of scalars produces invalid TOML without an error.
//
// It returns an error if it has to encode a channel, a function, a complex number, a
// non-nil map with non-string keys or a slice with a nil element.
// Fields that it skips, such as those that are unexported or tagged `toml:"-"`, are
// left out without an error, but omitempty does not skip a nil channel or function.
// A type with a MarshalTOML or MarshalText method encodes as that method decides.
// Invalid UTF-8 in a string and integers above the int64 maximum are written without
// an error, but Decode rejects them.
func (c *Codec[T]) Encode(w io.Writer, data T) error {
	encoder := toml.NewEncoder(w)
	return encoder.Encode(data)
}

// Decode deserializes TOML data from the reader into the provided type.
// It reads until EOF and decodes the whole input as one document. Empty input is
// not an error and leaves a struct or a non-nil map unchanged, so a second call on
// the same reader returns nil without decoding anything.
func (c *Codec[T]) Decode(r io.Reader, data *T) error {
	decoder := toml.NewDecoder(r)
	_, err := decoder.Decode(data)
	return err
}

// Marshal serializes the given data to TOML bytes.
// Like Encode, it needs a struct or a map, and the same values are errors.
func (c *Codec[T]) Marshal(data T) ([]byte, error) {
	var buf bytes.Buffer
	encoder := toml.NewEncoder(&buf)
	if err := encoder.Encode(data); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Unmarshal deserializes TOML bytes into the provided type.
// Empty input is not an error and leaves a struct or a non-nil map unchanged.
func (c *Codec[T]) Unmarshal(data []byte, v *T) error {
	return toml.Unmarshal(data, v)
}
