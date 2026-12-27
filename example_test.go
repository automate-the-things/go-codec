package codec_test

import (
	"errors"
	"fmt"

	codec "github.com/jeremyhahn/go-codec"
)

// A package that implements its own format registers it, usually from init.
func ExampleRegisterCodec() {
	const custom codec.Type = "example-custom"

	fmt.Println(codec.IsSupported(custom))
	codec.RegisterCodec(custom)
	fmt.Println(codec.IsSupported(custom))
	// Output:
	// false
	// true
}

// The error is a value, not a pointer, so declare the errors.As target as one.
func ExampleErrCodecNotSupported() {
	err := fmt.Errorf("load config: %w", codec.ErrCodecNotSupported{CodecType: "xml"})

	var unsupported codec.ErrCodecNotSupported
	if errors.As(err, &unsupported) {
		fmt.Println("unsupported format:", unsupported.CodecType)
	}
	// Output: unsupported format: xml
}
