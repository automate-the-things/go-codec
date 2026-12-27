package yaml_test

import (
	"fmt"

	"github.com/jeremyhahn/go-codec/pkg/yaml"
)

func ExampleCodec() {
	type Server struct {
		Host string `yaml:"host"`
		Port int    `yaml:"port"`
	}
	c := yaml.New[Server]()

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
	// host: localhost
	// port: 8080
	// localhost 8080 <nil>
}
