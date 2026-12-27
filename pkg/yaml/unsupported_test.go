package yaml

import (
	"bytes"
	"testing"
)

// textChan is a channel that marshals as text.
type textChan chan int

func (textChan) MarshalText() ([]byte, error) { return []byte("text"), nil }

// A value that has to be encoded and cannot be panics; a skipped field is left out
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
			C chan int   `yaml:"-"`
			F func()     `yaml:"-"`
			X complex128 `yaml:"-"`
		}{ch, fn, 1i}, want: "{}\n"},
		"unexported": {value: struct {
			c chan int
			f func()
		}{ch, fn}, want: "{}\n"},
		"nil channel with omitempty": {value: struct {
			C chan int `yaml:"c,omitempty"`
		}{}, fails: true},
		"nil function with omitempty": {value: struct {
			F func() `yaml:"f,omitempty"`
		}{}, fails: true},
		"channel":                 {value: struct{ C chan int }{ch}, fails: true},
		"function":                {value: struct{ F func() }{fn}, fails: true},
		"complex":                 {value: struct{ X complex128 }{1i}, fails: true},
		"own marshal method":      {value: struct{ C textChan }{textChan(ch)}, want: "c: text\n"},
		"empty slice of channels": {value: struct{ S []chan int }{[]chan int{}}, want: "s: []\n"},
		"nil slice of channels":   {value: struct{ S []chan int }{}, want: "s: []\n"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			codec := New[any]()
			encoders := map[string]func() ([]byte, error){
				"Marshal": func() ([]byte, error) { return codec.Marshal(tt.value) },
				"Encode": func() ([]byte, error) {
					var buf bytes.Buffer
					err := codec.Encode(&buf, tt.value)
					return buf.Bytes(), err
				},
			}
			for method, encode := range encoders {
				t.Run(method, func(t *testing.T) {
					defer func() {
						if r := recover(); (r != nil) != tt.fails {
							t.Errorf("panic = %v, want a panic: %v", r, tt.fails)
						}
					}()
					got, err := encode()
					if err != nil {
						t.Fatalf("unexpected error: %v", err)
					}
					if string(got) != tt.want {
						t.Errorf("got %q, want %q", got, tt.want)
					}
				})
			}
		})
	}
}
