package cbor

import (
	"bytes"
	"testing"

	"github.com/fxamacker/cbor/v2"
)

// cborChan is a channel with its own CBOR encoding, the text "own".
type cborChan chan int

func (cborChan) MarshalCBOR() ([]byte, error) { return []byte("\x63own"), nil }

// textChan is a channel that marshals as text.
type textChan chan int

func (textChan) MarshalText() ([]byte, error) { return []byte("text"), nil }

// A value that has to be encoded and cannot be is an error; a skipped field is left out
// without one, and a type with its own marshal method uses it.
func TestCodec_UnsupportedValues(t *testing.T) {
	ch := make(chan int)
	fn := func() {}

	tests := map[string]struct {
		value any
		want  string // the encoding, if fails is false
		fails bool
	}{
		"skipped by tag": {value: struct {
			C chan int   `cbor:"-"`
			F func()     `cbor:"-"`
			X complex128 `cbor:"-"`
		}{ch, fn, 1i}, want: "\xa0"},
		"unexported": {value: struct {
			c chan int
			f func()
		}{ch, fn}, want: "\xa0"},
		"nil channel with omitempty": {value: struct {
			C chan int `cbor:"c,omitempty"`
		}{}, fails: true},
		"nil function with omitempty": {value: struct {
			F func() `cbor:"f,omitempty"`
		}{}, fails: true},
		"channel":                 {value: struct{ C chan int }{ch}, fails: true},
		"function":                {value: struct{ F func() }{fn}, fails: true},
		"complex":                 {value: struct{ X complex128 }{1i}, fails: true},
		"own marshal method":      {value: struct{ C cborChan }{cborChan(ch)}, want: "\xa1aCcown"},
		"empty slice of channels": {value: struct{ S []chan int }{[]chan int{}}, fails: true},
		"nil slice of channels":   {value: struct{ S []chan int }{}, fails: true},
		"empty map of channels":   {value: struct{ M map[string]chan int }{map[string]chan int{}}, fails: true},
		"nil pointer to channel":  {value: struct{ P *chan int }{}, fails: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			codec := New[any]()
			got, err := codec.Marshal(tt.value)
			if (err != nil) != tt.fails {
				t.Fatalf("Marshal error = %v, want an error: %v", err, tt.fails)
			}
			var buf bytes.Buffer
			err = codec.Encode(&buf, tt.value)
			if (err != nil) != tt.fails {
				t.Fatalf("Encode error = %v, want an error: %v", err, tt.fails)
			}
			if tt.fails {
				return
			}
			if string(got) != tt.want {
				t.Errorf("Marshal = %q, want %q", got, tt.want)
			}
			if buf.String() != tt.want {
				t.Errorf("Encode = %q, want %q", buf.String(), tt.want)
			}
		})
	}
}

// A channel with only MarshalText panics by default and encodes as text when the
// TextMarshaler option is on.
func TestCodec_TextMarshalerChannel(t *testing.T) {
	t.Run("default", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Error("expected a panic")
			}
		}()
		_, _ = New[textChan]().Marshal(make(textChan))
	})
	t.Run("option on", func(t *testing.T) {
		codec, err := NewWithOptions[textChan](cbor.DecOptions{}, cbor.EncOptions{
			TextMarshaler: cbor.TextMarshalerTextString,
		})
		if err != nil {
			t.Fatal(err)
		}
		got, err := codec.Marshal(make(textChan))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != "dtext" { // 0x64 is a text string of four bytes
			t.Errorf("got %q, want %q", got, "dtext")
		}
	})
}
