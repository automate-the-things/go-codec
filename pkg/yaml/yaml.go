// Package yaml encodes and decodes YAML with gopkg.in/yaml.v3.
// Importing it registers codec.YAML.
package yaml

import (
	"io"

	codec "github.com/jeremyhahn/go-codec"
	"gopkg.in/yaml.v3"
)

func init() {
	codec.RegisterCodec(codec.YAML)
}

// Codec implements the codec.Codec interface for YAML serialization.
type Codec[T any] struct{}

// New creates a new YAML codec.
func New[T any]() *Codec[T] {
	return &Codec[T]{}
}

// Encode serializes the given data to the writer using YAML.
// It writes no "---" separator, so repeated calls on one writer do not produce a
// multi-document stream.
//
// It panics if it has to encode a type YAML cannot represent, such as a channel, a
// function or a complex number.
// Fields that it skips, such as those that are unexported or tagged `yaml:"-"`, are
// left out without a panic, but omitempty does not skip a nil channel or function.
// A type with a MarshalYAML or MarshalText method encodes as that method decides.
func (c *Codec[T]) Encode(w io.Writer, data T) error {
	encoder := yaml.NewEncoder(w)
	if err := encoder.Encode(data); err != nil {
		_ = encoder.Close()
		return err
	}
	return encoder.Close()
}

// Decode deserializes YAML data from the reader into the provided type.
// It decodes only the first document. It returns io.EOF if the reader is empty or
// holds only comments, and panics if data is nil.
//
// Each call buffers input past its document and then drops it, so a second call
// on the same reader can skip documents, start inside one, or return io.EOF. Use
// one reader per document, or a yaml.Decoder from gopkg.in/yaml.v3 for a stream.
func (c *Codec[T]) Decode(r io.Reader, data *T) error {
	decoder := yaml.NewDecoder(r)
	return decoder.Decode(data)
}

// Marshal serializes the given data to YAML bytes.
// It panics if it has to encode a type YAML cannot represent, such as a channel, a
// function or a complex number.
// Fields that it skips, such as those that are unexported or tagged `yaml:"-"`, are
// left out without a panic, but omitempty does not skip a nil channel or function.
// A type with a MarshalYAML or MarshalText method encodes as that method decides.
func (c *Codec[T]) Marshal(data T) ([]byte, error) {
	return yaml.Marshal(data)
}

// Unmarshal deserializes YAML bytes into the provided type.
// It decodes only the first document. Empty input is not an error and leaves v
// unchanged. It panics if v is nil and the input has a document.
func (c *Codec[T]) Unmarshal(data []byte, v *T) error {
	return yaml.Unmarshal(data, v)
}
