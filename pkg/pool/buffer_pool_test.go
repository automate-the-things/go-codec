package pool

import (
	"bytes"
	"testing"
)

func TestGetBytesBuffer(t *testing.T) {
	buf := GetBytesBuffer()
	if buf == nil {
		t.Fatal("GetBytesBuffer() returned nil")
	}
	if buf.Len() != 0 {
		t.Errorf("Buffer length = %d, want 0", buf.Len())
	}

	buf.WriteString("test")
	PutBytesBuffer(buf)

	// Get another buffer
	buf2 := GetBytesBuffer()
	if buf2.Len() != 0 {
		t.Errorf("Buffer not reset, length = %d, want 0", buf2.Len())
	}
	PutBytesBuffer(buf2)
}

func TestPutBytesBuffer_LargeBuffer(t *testing.T) {
	buf := bytes.NewBuffer(make([]byte, 0, Size64K*2))
	PutBytesBuffer(buf)
	// Should not panic, but won't actually pool the buffer
}

func TestPutBytesBuffer_DropsLargeBuffer(t *testing.T) {
	// The documented limit, written out so that a change to Size64K fails here.
	const limit = 64 * 1024
	if Size64K != limit {
		t.Errorf("Size64K = %d, want %d", Size64K, limit)
	}

	// sync.Pool may drop any value, and does so at random under the race
	// detector, so one round could miss a buffer that was wrongly kept; 100
	// rounds make that negligible. A dropped buffer never comes back, so
	// correct code always passes.
	for i := 0; i < 100; i++ {
		large := bytes.NewBuffer(make([]byte, 0, limit+1))
		PutBytesBuffer(large)
		if got := GetBytesBuffer(); got == large {
			t.Fatalf("GetBytesBuffer() returned a buffer of capacity %d, want buffers over %d dropped", got.Cap(), limit)
		}
	}
}

func TestPutBytesBuffer_Nil(t *testing.T) {
	// Should not panic when passing nil
	PutBytesBuffer(nil)
}

func BenchmarkBytesBufferPool(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		buf := GetBytesBuffer()
		buf.WriteString("some data to test")
		PutBytesBuffer(buf)
	}
}

func BenchmarkBytesBufferDirect(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		buf := new(bytes.Buffer)
		buf.WriteString("some data to test")
	}
}
