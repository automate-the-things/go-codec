package msgpack_test

import (
	"bytes"
	"fmt"

	"github.com/jeremyhahn/go-codec/pkg/msgpack"
)

func ExampleCodec() {
	type Event struct {
		ID   int64  `msgpack:"id"`
		Type string `msgpack:"type"`
	}
	c := msgpack.New[Event]()

	data, err := c.Marshal(Event{ID: 7, Type: "login"})
	if err != nil {
		fmt.Println(err)
		return
	}

	var event Event
	err = c.Unmarshal(data, &event)
	fmt.Println(event.ID, event.Type, err)
	// Output: 7 login <nil>
}

// A *bytes.Buffer is an io.ByteScanner, so repeated calls read value by value.
func ExampleCodec_Decode() {
	c := msgpack.New[string]()

	var buf bytes.Buffer
	for _, s := range []string{"first", "second"} {
		if err := c.Encode(&buf, s); err != nil {
			fmt.Println(err)
			return
		}
	}

	for range 3 {
		var s string
		err := c.Decode(&buf, &s)
		fmt.Printf("%q %v\n", s, err)
	}
	// Output:
	// "first" <nil>
	// "second" <nil>
	// "" EOF
}
