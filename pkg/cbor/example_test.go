package cbor_test

import (
	"errors"
	"fmt"

	fxcbor "github.com/fxamacker/cbor/v2"
	"github.com/jeremyhahn/go-codec/pkg/cbor"
)

func ExampleCodec() {
	type Message struct {
		Version int    `cbor:"v"`
		Type    string `cbor:"t"`
	}
	c := cbor.New[Message]()

	data, err := c.Marshal(Message{Version: 1, Type: "ping"})
	if err != nil {
		fmt.Println(err)
		return
	}

	var msg Message
	err = c.Unmarshal(data, &msg)
	fmt.Println(msg.Version, msg.Type, err)
	// Output: 1 ping <nil>
}

func ExampleNewWithOptions() {
	c, err := cbor.NewWithOptions[map[string]int](fxcbor.DecOptions{
		DupMapKey: fxcbor.DupMapKeyEnforcedAPF,
	}, fxcbor.CoreDetEncOptions())
	if err != nil {
		fmt.Println(err)
		return
	}

	// {"a": 1, "a": 2}
	var m map[string]int
	err = c.Unmarshal([]byte{0xa2, 0x61, 'a', 1, 0x61, 'a', 2}, &m)

	var dup *fxcbor.DupMapKeyError
	fmt.Println(errors.As(err, &dup))
	// Output: true
}
