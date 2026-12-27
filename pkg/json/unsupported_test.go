package json

import (
	"bytes"
	"math"
	"testing"
)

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
			C chan int   `json:"-"`
			F func()     `json:"-"`
			X complex128 `json:"-"`
		}{ch, fn, 1i}, want: "{}"},
		"unexported": {value: struct {
			c chan int
			f func()
		}{ch, fn}, want: "{}"},
		"nil channel with omitempty": {value: struct {
			C chan int `json:"c,omitempty"`
		}{}, fails: true},
		"nil function with omitempty": {value: struct {
			F func() `json:"f,omitempty"`
		}{}, fails: true},
		"channel":                 {value: struct{ C chan int }{ch}, fails: true},
		"function":                {value: struct{ F func() }{fn}, fails: true},
		"complex":                 {value: struct{ X complex128 }{1i}, fails: true},
		"own marshal method":      {value: struct{ C textChan }{textChan(ch)}, want: `{"C":"text"}`},
		"empty slice of channels": {value: struct{ S []chan int }{[]chan int{}}, want: `{"S":[]}`},
		"nil slice of channels":   {value: struct{ S []chan int }{}, want: `{"S":null}`},
		"NaN":                     {value: math.NaN(), fails: true},
		"infinity":                {value: math.Inf(1), fails: true},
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
			if buf.String() != tt.want+"\n" {
				t.Errorf("Encode = %q, want %q", buf.String(), tt.want)
			}
		})
	}
}
