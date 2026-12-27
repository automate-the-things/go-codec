// Package bson encodes and decodes BSON with go.mongodb.org/mongo-driver/bson.
// Importing it registers codec.BSON.
package bson

import (
	"io"

	codec "github.com/jeremyhahn/go-codec"
	"go.mongodb.org/mongo-driver/bson"
)

func init() {
	codec.RegisterCodec(codec.BSON)
}

// Codec implements the codec.Codec interface for BSON serialization.
type Codec[T any] struct{}

// New creates a new BSON codec.
func New[T any]() *Codec[T] {
	return &Codec[T]{}
}

// Encode serializes the given data to the writer using BSON.
// T must encode to a document, so use a struct, a map, the driver's bson.D or
// bson.Raw, or a type whose own BSON marshal method returns a document. Without such
// a method, a bare scalar, a slice of anything but bson.E, or a nil pointer returns
// an error, and so does a nil bson.D or bson.Raw.
//
// It also returns an error if it has to encode a channel, a function, a complex
// number, an empty slice or map of one of these, an unsigned integer above the int64
// maximum, a key with a null byte, or a map entry whose key is a bool, a float or a
// struct without a MarshalText method.
// Fields that it skips, such as those that are unexported or tagged `bson:"-"`, are
// left out without an error, but omitempty does not skip a nil channel or function.
// A type with a MarshalBSON or MarshalBSONValue method encodes as that method
// decides; MarshalText applies only to map keys.
func (c *Codec[T]) Encode(w io.Writer, data T) error {
	bytes, err := bson.Marshal(data)
	if err == nil {
		_, err = w.Write(bytes)
	}
	return err
}

// Decode deserializes BSON data from the reader into the provided type.
// It reads until EOF, and the input must be exactly one document: bytes after it
// are an error. It returns io.EOF if the reader is empty, as it is on a second
// call, and can also return io.EOF for truncated input.
func (c *Codec[T]) Decode(r io.Reader, data *T) error {
	bytes, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	return bson.Unmarshal(bytes, data)
}

// Marshal serializes the given data to BSON bytes.
// Like Encode, it needs a value that encodes to a document, and the same values are
// errors.
func (c *Codec[T]) Marshal(data T) ([]byte, error) {
	return bson.Marshal(data)
}

// Unmarshal deserializes BSON bytes into the provided type.
// The input must be exactly one document: bytes after it are an error. It returns
// io.EOF if data is empty, and can also return io.EOF for truncated input.
func (c *Codec[T]) Unmarshal(data []byte, v *T) error {
	return bson.Unmarshal(data, v)
}
