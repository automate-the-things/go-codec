package json

import (
	"bytes"
	"encoding/json"

	"github.com/jeremyhahn/go-codec/pkg/pool"
)

// OptimizedCodec implements the codec.OptimizedCodec interface for JSON. Its
// buffer methods can reduce allocations but do not remove them.
type OptimizedCodec[T any] struct {
	*Codec[T]
}

// NewPool creates a new optimized JSON codec that encodes through pooled buffers.
func NewPool[T any]() *OptimizedCodec[T] {
	return &OptimizedCodec[T]{
		Codec: New[T](),
	}
}

// encodeTo writes data to byteBuf as JSON and returns the encoded bytes without
// the trailing newline that json.Encoder adds. The result aliases byteBuf, so the
// caller must copy it before returning byteBuf to the pool.
func encodeTo[T any](byteBuf *bytes.Buffer, data T) ([]byte, error) {
	if err := json.NewEncoder(byteBuf).Encode(data); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(byteBuf.Bytes(), []byte{'\n'}), nil
}

// MarshalTo marshals data into buf and returns the used portion. If buf is too
// small, it returns a newly allocated slice. It overwrites buf from the start, up
// to its capacity. On error it returns nil.
func (c *OptimizedCodec[T]) MarshalTo(buf []byte, data T) ([]byte, error) {
	// Use a bytes.Buffer from pool for marshaling
	byteBuf := pool.GetBytesBuffer()
	defer pool.PutBytesBuffer(byteBuf)

	encoded, err := encodeTo(byteBuf, data)
	if err != nil {
		return nil, err
	}

	// If provided buffer is large enough, copy into it
	if cap(buf) >= len(encoded) {
		buf = buf[:len(encoded)]
		copy(buf, encoded)
		return buf, nil
	}

	// Otherwise allocate new buffer
	result := make([]byte, len(encoded))
	copy(result, encoded)
	return result, nil
}

// AppendMarshal appends the marshaled data to buf and returns the extended buffer.
// It adds no separator between values. On error it returns buf unchanged.
func (c *OptimizedCodec[T]) AppendMarshal(buf []byte, data T) ([]byte, error) {
	// Use a bytes.Buffer from pool for marshaling
	byteBuf := pool.GetBytesBuffer()
	defer pool.PutBytesBuffer(byteBuf)

	encoded, err := encodeTo(byteBuf, data)
	if err != nil {
		return buf, err
	}

	// Append to existing buffer
	return append(buf, encoded...), nil
}

// UnmarshalFrom unmarshals data into v. The scratch buffer is ignored; pass nil.
func (c *OptimizedCodec[T]) UnmarshalFrom(data []byte, v *T, scratch []byte) error {
	return json.Unmarshal(data, v)
}
