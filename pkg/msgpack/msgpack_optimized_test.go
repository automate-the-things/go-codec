package msgpack

import (
	"errors"
	"io"
	"testing"

	codec "github.com/jeremyhahn/go-codec"
)

// NewPool must return a codec.OptimizedCodec[T].
var _ codec.OptimizedCodec[TestStruct] = NewPool[TestStruct]()

func TestOptimizedCodec_MarshalTo(t *testing.T) {
	codec := NewPool[TestStruct]()
	data := TestStruct{
		Name:  "John Doe",
		Age:   30,
		Email: "john@example.com",
	}

	buf := make([]byte, 0, 256)
	result, err := codec.MarshalTo(buf, data)
	if err != nil {
		t.Fatalf("MarshalTo failed: %v", err)
	}

	// Verify result is using the provided buffer
	if cap(result) != cap(buf) {
		t.Errorf("expected result to use provided buffer, got different capacity")
	}

	// Verify we can unmarshal it back
	var unmarshaled TestStruct
	err = codec.Unmarshal(result, &unmarshaled)
	if err != nil {
		t.Fatalf("Unmarshal verification failed: %v", err)
	}

	if unmarshaled.Name != data.Name {
		t.Errorf("expected name '%s', got '%s'", data.Name, unmarshaled.Name)
	}
}

func TestOptimizedCodec_MarshalTo_NilBuffer(t *testing.T) {
	codec := NewPool[TestStruct]()
	data := TestStruct{
		Name:  "John Doe",
		Age:   30,
		Email: "john@example.com",
	}

	result, err := codec.MarshalTo(nil, data)
	if err != nil {
		t.Fatalf("MarshalTo with nil buffer failed: %v", err)
	}

	if len(result) == 0 {
		t.Error("expected non-empty result")
	}
}

func TestOptimizedCodec_AppendMarshal(t *testing.T) {
	codec := NewPool[TestStruct]()
	data := TestStruct{
		Name:  "John Doe",
		Age:   30,
		Email: "john@example.com",
	}

	buf := []byte("prefix")
	result, err := codec.AppendMarshal(buf, data)
	if err != nil {
		t.Fatalf("AppendMarshal failed: %v", err)
	}

	// Verify prefix is still there
	if string(result[:6]) != "prefix" {
		t.Errorf("expected prefix to be preserved, got %s", string(result[:6]))
	}

	// Verify the bytes after the prefix decode to the value
	var decoded TestStruct
	if err := codec.Unmarshal(result[len(buf):], &decoded); err != nil {
		t.Fatalf("Unmarshal of the appended bytes failed: %v", err)
	}
	if decoded != data {
		t.Errorf("decoded value = %+v, want %+v", decoded, data)
	}
}

func TestOptimizedCodec_UnmarshalFrom(t *testing.T) {
	codec := NewPool[TestStruct]()
	data := TestStruct{
		Name:  "Jane Doe",
		Age:   25,
		Email: "jane@example.com",
	}

	marshaled, err := codec.Marshal(data)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var result TestStruct
	scratch := make([]byte, 256)
	err = codec.UnmarshalFrom(marshaled, &result, scratch)
	if err != nil {
		t.Fatalf("UnmarshalFrom failed: %v", err)
	}

	if result.Name != data.Name {
		t.Errorf("expected name '%s', got '%s'", data.Name, result.Name)
	}
	if result.Age != data.Age {
		t.Errorf("expected age %d, got %d", data.Age, result.Age)
	}
}

func TestOptimizedCodec_InvalidData(t *testing.T) {
	codec := NewPool[TestStruct]()
	invalidData := []byte{0xff, 0xff, 0xff}

	var result TestStruct
	scratch := make([]byte, 256)
	err := codec.UnmarshalFrom(invalidData, &result, scratch)
	if err == nil {
		t.Fatal("expected error for invalid MessagePack, got nil")
	}
}

func TestOptimizedCodec_UnmarshalFrom_MatchesUnmarshal(t *testing.T) {
	c := NewPool[TestStruct]()
	want := TestStruct{Name: "Jane Doe", Age: 25, Email: "jane@example.com"}
	encoded, err := c.Marshal(want)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	// decode checks that both methods give the same value and the same error.
	decode := func(t *testing.T, data []byte) (TestStruct, error) {
		t.Helper()
		var got, gotFrom TestStruct
		err := c.Unmarshal(data, &got)
		errFrom := c.UnmarshalFrom(data, &gotFrom, nil)
		if (err == nil) != (errFrom == nil) || (err != nil && err.Error() != errFrom.Error()) {
			t.Errorf("Unmarshal error = %v, UnmarshalFrom error = %v", err, errFrom)
		}
		if got != gotFrom {
			t.Errorf("Unmarshal value = %+v, UnmarshalFrom value = %+v", got, gotFrom)
		}
		return gotFrom, errFrom
	}

	t.Run("empty", func(t *testing.T) {
		for _, data := range [][]byte{nil, {}} {
			if _, err := decode(t, data); !errors.Is(err, io.EOF) {
				t.Errorf("error = %v, want io.EOF", err)
			}
		}
	})

	t.Run("truncated", func(t *testing.T) {
		for n := 1; n < len(encoded); n++ {
			if _, err := decode(t, encoded[:n]); err == nil {
				t.Errorf("first %d of %d bytes: expected an error, got nil", n, len(encoded))
			}
		}
	})

	t.Run("trailing bytes", func(t *testing.T) {
		for _, tail := range [][]byte{{0x00}, {0xc1}, encoded} {
			data := append(append([]byte{}, encoded...), tail...)
			got, err := decode(t, data)
			if err != nil {
				t.Errorf("tail %x: error = %v, want nil", tail, err)
			}
			if got != want {
				t.Errorf("tail %x: value = %+v, want %+v", tail, got, want)
			}
		}
	})
}

func TestOptimizedCodec_BufferReuse(t *testing.T) {
	codec := NewPool[TestStruct]()
	data := TestStruct{
		Name:  "Test User",
		Age:   30,
		Email: "test@example.com",
	}

	// Use the same buffer multiple times
	buf := make([]byte, 0, 256)
	for i := 0; i < 10; i++ {
		buf = buf[:0] // Reset length
		result, err := codec.MarshalTo(buf, data)
		if err != nil {
			t.Fatalf("MarshalTo iteration %d failed: %v", i, err)
		}

		// Verify buffer is being reused
		if cap(result) != cap(buf) {
			t.Errorf("iteration %d: expected buffer to be reused", i)
		}
	}
}

// unmarshalableType is a type that cannot be marshaled to MessagePack
type unmarshalableType struct {
	Ch chan int `msgpack:"ch"`
}

func TestOptimizedCodec_MarshalTo_Error(t *testing.T) {
	codec := NewPool[unmarshalableType]()
	data := unmarshalableType{Ch: make(chan int)}

	buf := make([]byte, 0, 256)
	_, err := codec.MarshalTo(buf, data)
	if err == nil {
		t.Fatal("expected error for unmarshalable type, got nil")
	}
}

func TestOptimizedCodec_MarshalTo_SmallBuffer(t *testing.T) {
	codec := NewPool[TestStruct]()
	data := TestStruct{
		Name:  "John Doe",
		Age:   30,
		Email: "john@example.com",
	}

	// Use a buffer that is too small to hold the result
	buf := make([]byte, 0, 1)
	result, err := codec.MarshalTo(buf, data)
	if err != nil {
		t.Fatalf("MarshalTo failed: %v", err)
	}

	// Result should be a new buffer, not the provided one
	if cap(result) == cap(buf) {
		t.Error("expected result to use new buffer when provided buffer is too small")
	}

	// Verify we can unmarshal it back
	var unmarshaled TestStruct
	err = codec.Unmarshal(result, &unmarshaled)
	if err != nil {
		t.Fatalf("Unmarshal verification failed: %v", err)
	}

	if unmarshaled.Name != data.Name {
		t.Errorf("expected name '%s', got '%s'", data.Name, unmarshaled.Name)
	}
}

func TestOptimizedCodec_AppendMarshal_Error(t *testing.T) {
	codec := NewPool[unmarshalableType]()
	data := unmarshalableType{Ch: make(chan int)}

	buf := []byte("prefix")
	result, err := codec.AppendMarshal(buf, data)
	if err == nil {
		t.Fatal("expected error for unmarshalable type, got nil")
	}

	// Verify original buffer is returned on error
	if string(result) != "prefix" {
		t.Errorf("expected original buffer on error, got %s", string(result))
	}
}
