package protobuf_test

import (
	"fmt"

	"github.com/jeremyhahn/go-codec/pkg/protobuf"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

// The type parameter is the message pointer type.
func ExampleCodec() {
	c := protobuf.New[*wrapperspb.StringValue]()

	data, err := c.Marshal(wrapperspb.String("hello"))
	if err != nil {
		fmt.Println(err)
		return
	}

	msg := &wrapperspb.StringValue{} // must not be nil
	err = c.Unmarshal(data, &msg)
	fmt.Println(msg.GetValue(), err)
	// Output: hello <nil>
}
