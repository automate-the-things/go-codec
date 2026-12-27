// Package pool shares reusable bytes.Buffer values between the optimized codecs.
package pool

import (
	"bytes"
	"sync"
)

const (
	// Size64K is the largest buffer capacity, in bytes, that PutBytesBuffer keeps.
	// Dropping larger buffers prevents memory bloat.
	Size64K = 65536
)

var (
	// bytesBufferPool is a pool for bytes.Buffer objects
	bytesBufferPool = &sync.Pool{
		New: func() any {
			return new(bytes.Buffer)
		},
	}
)

// GetBytesBuffer returns an empty bytes.Buffer from the pool.
// Return it with PutBytesBuffer when done.
func GetBytesBuffer() *bytes.Buffer {
	buf := bytesBufferPool.Get().(*bytes.Buffer)
	buf.Reset()
	return buf
}

// PutBytesBuffer resets buf and returns it to the pool. It ignores a nil buffer
// and a buffer whose capacity exceeds Size64K. Do not use buf, or a slice from
// its Bytes method, after the call: another caller may get the same buffer.
func PutBytesBuffer(buf *bytes.Buffer) {
	if buf == nil {
		return
	}
	// Only pool buffers under a reasonable size to prevent memory bloat
	if buf.Cap() > Size64K {
		return
	}
	buf.Reset()
	bytesBufferPool.Put(buf)
}
