package toml_test

import (
	"fmt"

	"github.com/jeremyhahn/go-codec/pkg/toml"
)

func ExampleCodec() {
	type Server struct {
		Host string `toml:"host"`
		Port int    `toml:"port"`
	}
	c := toml.New[Server]()

	data, err := c.Marshal(Server{Host: "localhost", Port: 8080})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Print(string(data))

	var server Server
	err = c.Unmarshal(data, &server)
	fmt.Println(server.Host, server.Port, err)
	// Output:
	// host = "localhost"
	// port = 8080
	// localhost 8080 <nil>
}
