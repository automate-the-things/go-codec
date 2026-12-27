package bson

import (
	"bytes"
	"testing"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/bsontype"
)

// bsonChan is a channel with its own BSON encoding.
type bsonChan chan int

func (bsonChan) MarshalBSONValue() (bsontype.Type, []byte, error) {
	return bson.MarshalValue("own")
}

// textChan is a channel that marshals as text, which BSON uses only for map keys.
type textChan chan int

func (textChan) MarshalText() ([]byte, error) { return []byte("text"), nil }

// textKey is a bool map key that marshals as text.
type textKey bool

func (textKey) MarshalText() ([]byte, error) { return []byte("k"), nil }

// document is a scalar that marshals as a document.
type document int

func (document) MarshalBSON() ([]byte, error) {
	return bson.Marshal(bson.D{{Key: "k", Value: int32(1)}})
}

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
			C chan int   `bson:"-"`
			F func()     `bson:"-"`
			X complex128 `bson:"-"`
		}{ch, fn, 1i}, want: "\x05\x00\x00\x00\x00"},
		"unexported": {value: struct {
			c chan int
			f func()
		}{ch, fn}, want: "\x05\x00\x00\x00\x00"},
		"nil channel with omitempty": {value: struct {
			C chan int `bson:"c,omitempty"`
		}{}, fails: true},
		"nil function with omitempty": {value: struct {
			F func() `bson:"f,omitempty"`
		}{}, fails: true},
		"channel":  {value: struct{ C chan int }{ch}, fails: true},
		"function": {value: struct{ F func() }{fn}, fails: true},
		"complex":  {value: struct{ X complex128 }{1i}, fails: true},
		"own marshal method": {value: struct{ C bsonChan }{bsonChan(ch)},
			want: "\x10\x00\x00\x00\x02c\x00\x04\x00\x00\x00own\x00\x00"},
		"text marshal method":     {value: struct{ C textChan }{textChan(ch)}, fails: true},
		"empty slice of channels": {value: struct{ S []chan int }{[]chan int{}}, fails: true},
		"nil slice of channels":   {value: struct{ S []chan int }{}, want: "\x08\x00\x00\x00\x0as\x00\x00"},
		"empty map of channels":   {value: map[string]chan int{}, fails: true},
		"bool key":                {value: map[bool]int{true: 1}, fails: true},
		"no bool key":             {value: map[bool]int{}, want: "\x05\x00\x00\x00\x00"},
		"bool key with text":      {value: map[textKey]int32{true: 1}, want: "\x0c\x00\x00\x00\x10k\x00\x01\x00\x00\x00\x00"},
		"scalar":                  {value: 1, fails: true},
		"scalar document":         {value: document(1), want: "\x0c\x00\x00\x00\x10k\x00\x01\x00\x00\x00\x00"},
		"slice of bson.E":         {value: []bson.E{{Key: "k", Value: int32(1)}}, want: "\x0c\x00\x00\x00\x10k\x00\x01\x00\x00\x00\x00"},
		"nil bson.D":              {value: bson.D(nil), fails: true},
		"nil bson.Raw":            {value: bson.Raw(nil), fails: true},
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
