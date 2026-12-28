package bson_test

import (
	"fmt"

	"github.com/jeremyhahn/go-codec/pkg/bson"
)

func ExampleCodec() {
	type Document struct {
		ID   string   `bson:"_id"`
		Tags []string `bson:"tags"`
	}
	c := bson.New[Document]()

	data, err := c.Marshal(Document{ID: "a1", Tags: []string{"x", "y"}})
	if err != nil {
		fmt.Println(err)
		return
	}

	var doc Document
	err = c.Unmarshal(data, &doc)
	fmt.Println(doc.ID, doc.Tags, err)
	// Output: a1 [x y] <nil>
}
