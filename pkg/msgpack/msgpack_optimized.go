package msgpack

import (
	"bytes"

	"github.com/jeremyhahn/go-codec/pkg/pool"
	"github.com/vmihailenco/msgpack/v5"
)

// OptimizedCodec implements the codec.OptimizedCodec interface for MessagePack. Its
// buffer methods can reduce allocations but do not remove them.
type OptimizedCodec[T any] struct {
	*Codec[T]
}

// NewPool creates a new optimized MessagePack codec that encodes through pooled buffers.
func NewPool[T any]() *OptimizedCodec[T] {
	return &OptimizedCodec[T]{
		Codec: New[T](),
	}
}

// MarshalTo marshals data into buf and returns the used portion. If buf is too
// small, it returns a newly allocated slice.
func (c *OptimizedCodec[T]) MarshalTo(buf []byte, data T) ([]byte, error) {
	// Use a bytes.Buffer from pool for marshaling
	byteBuf := pool.GetBytesBuffer()
	defer pool.PutBytesBuffer(byteBuf)

	encoder := msgpack.NewEncoder(byteBuf)
	if err := encoder.Encode(data); err != nil {
		return nil, err
	}

	encoded := byteBuf.Bytes()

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
func (c *OptimizedCodec[T]) AppendMarshal(buf []byte, data T) ([]byte, error) {
	// Use a bytes.Buffer from pool for marshaling
	byteBuf := pool.GetBytesBuffer()
	defer pool.PutBytesBuffer(byteBuf)

	encoder := msgpack.NewEncoder(byteBuf)
	if err := encoder.Encode(data); err != nil {
		return buf, err
	}

	// Append to existing buffer
	return append(buf, byteBuf.Bytes()...), nil
}

// UnmarshalFrom unmarshals data into v. The scratch buffer is ignored; pass nil.
func (c *OptimizedCodec[T]) UnmarshalFrom(data []byte, v *T, scratch []byte) error {
	// Use bytes.Reader from the data directly to avoid allocation
	reader := bytes.NewReader(data)
	decoder := msgpack.NewDecoder(reader)
	return decoder.Decode(v)
}
