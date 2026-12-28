package json_test

import (
	"fmt"

	"github.com/jeremyhahn/go-codec/pkg/json"
)

func ExampleCodec() {
	type User struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}
	c := json.New[User]()

	data, err := c.Marshal(User{Name: "Ada", Age: 36})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(data))

	var user User
	err = c.Unmarshal(data, &user)
	fmt.Println(user.Name, user.Age, err)
	// Output:
	// {"name":"Ada","age":36}
	// Ada 36 <nil>
}

func ExampleOptimizedCodec_MarshalTo() {
	c := json.NewPool[[]int]()
	buf := make([]byte, 0, 64)

	for _, v := range [][]int{{1, 2}, {3}} {
		out, err := c.MarshalTo(buf, v) // overwrites the previous value
		fmt.Println(string(out), err)
	}
	// Output:
	// [1,2] <nil>
	// [3] <nil>
}
