package toml

import (
	"bytes"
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
			C chan int   `toml:"-"`
			F func()     `toml:"-"`
			X complex128 `toml:"-"`
		}{ch, fn, 1i}, want: ""},
		"unexported": {value: struct {
			c chan int
			f func()
		}{ch, fn}, want: ""},
		"nil channel with omitempty": {value: struct {
			C chan int `toml:"c,omitempty"`
		}{}, fails: true},
		"nil function with omitempty": {value: struct {
			F func() `toml:"f,omitempty"`
		}{}, fails: true},
		"channel":                  {value: struct{ C chan int }{ch}, fails: true},
		"function":                 {value: struct{ F func() }{fn}, fails: true},
		"complex":                  {value: struct{ X complex128 }{1i}, fails: true},
		"own marshal method":       {value: struct{ C textChan }{textChan(ch)}, want: "C = \"text\"\n"},
		"empty slice of channels":  {value: struct{ S []chan int }{[]chan int{}}, want: "S = []\n"},
		"nil slice of channels":    {value: struct{ S []chan int }{}, want: ""},
		"empty map with int keys":  {value: struct{ M map[int]int }{map[int]int{}}, fails: true},
		"nil map with int keys":    {value: struct{ M map[int]int }{}, want: ""},
		"slice with a nil element": {value: struct{ S []*int }{[]*int{nil}}, fails: true},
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
