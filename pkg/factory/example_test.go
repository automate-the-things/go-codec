package factory_test

import (
	"fmt"

	codec "github.com/jeremyhahn/go-codec"
	"github.com/jeremyhahn/go-codec/pkg/factory"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

func ExampleNew() {
	for _, format := range []codec.Type{codec.JSON, codec.YAML} {
		c, err := factory.New[map[string]int](format)
		if err != nil {
			fmt.Println(err)
			return
		}
		data, err := c.Marshal(map[string]int{"port": 8080})
		fmt.Printf("%s: %q %v\n", format, data, err)
	}
	// Output:
	// json: "{\"port\":8080}" <nil>
	// yaml: "port: 8080\n" <nil>
}

func ExampleNewProtoBuf() {
	c, err := factory.NewProtoBuf[*wrapperspb.Int64Value]()
	if err != nil {
		fmt.Println(err)
		return
	}

	data, err := c.Marshal(wrapperspb.Int64(5))
	fmt.Printf("%x %v\n", data, err)
	// Output: 0805 <nil>
}
