package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/jeremyhahn/go-codec"
	"github.com/jeremyhahn/go-codec/pkg/factory"
)

// Person demonstrates struct tags for all supported codecs
type Person struct {
	Name  string `json:"name" yaml:"name" toml:"name" msgpack:"name" bson:"name" cbor:"name"`
	Age   int    `json:"age" yaml:"age" toml:"age" msgpack:"age" bson:"age" cbor:"age"`
	Email string `json:"email" yaml:"email" toml:"email" msgpack:"email" bson:"email" cbor:"email"`
}

// Text formats print as they are; binary formats print as hex.
const (
	textFormat   = "Encoded (%d bytes):\n%s\n"
	binaryFormat = "Encoded (%d bytes): %x\n"
)

func main() {
	person := Person{
		Name:  "John Doe",
		Age:   30,
		Email: "john@example.com",
	}

	fmt.Println("=== go-codec Demo ===")
	fmt.Println()
	fmt.Println("Demonstrating all supported serialization formats.")
	fmt.Println()

	// Text formats
	fmt.Println("--- JSON ---")
	demoCodec(codec.JSON, person, textFormat)

	fmt.Println("\n--- YAML ---")
	demoCodec(codec.YAML, person, textFormat)

	fmt.Println("\n--- TOML ---")
	demoCodec(codec.TOML, person, textFormat)

	// Binary formats
	fmt.Println("\n--- MessagePack ---")
	demoCodec(codec.MsgPack, person, binaryFormat)

	fmt.Println("\n--- BSON ---")
	demoCodec(codec.BSON, person, binaryFormat)

	fmt.Println("\n--- CBOR ---")
	demoCodec(codec.CBOR, person, binaryFormat)

	fmt.Println("\n=== Demo Complete ===")
	fmt.Println("See examples/protobuf/ for Protocol Buffers example.")
}

// demoCodec round-trips person through one codec. encodedFormat prints the length
// and the bytes of the encoded value.
func demoCodec(codecType codec.Type, person Person, encodedFormat string) {
	c, err := factory.New[Person](codecType)
	if err != nil {
		log.Fatalf("Failed to create %s codec: %v", codecType, err)
	}

	// Marshal to bytes
	data, err := c.Marshal(person)
	if err != nil {
		log.Fatalf("Failed to marshal: %v", err)
	}

	fmt.Printf(encodedFormat, len(data), data)

	// Unmarshal from bytes
	var decoded Person
	err = c.Unmarshal(data, &decoded)
	if err != nil {
		log.Fatalf("Failed to unmarshal: %v", err)
	}

	fmt.Printf("Decoded: %+v\n", decoded)

	// Stream encoding/decoding
	var buf bytes.Buffer
	err = c.Encode(&buf, person)
	if err != nil {
		log.Fatalf("Failed to encode: %v", err)
	}

	var streamDecoded Person
	err = c.Decode(&buf, &streamDecoded)
	if err != nil {
		log.Fatalf("Failed to decode: %v", err)
	}

	fmt.Printf("Stream decoded: %+v\n", streamDecoded)
}
