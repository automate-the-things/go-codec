package protobuf

import (
	"bytes"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
)

// Empty input is an error for a message with a required field, and the message is
// still cleared.
func TestCodec_EmptyInputRequiredField(t *testing.T) {
	type message = *descriptorpb.UninterpretedOption_NamePart
	codec := New[message]()

	tests := map[string]func(*message) error{
		"Decode":    func(m *message) error { return codec.Decode(bytes.NewReader(nil), m) },
		"Unmarshal": func(m *message) error { return codec.Unmarshal(nil, m) },
	}
	for name, decode := range tests {
		t.Run(name, func(t *testing.T) {
			msg := &descriptorpb.UninterpretedOption_NamePart{
				NamePart:    proto.String("name"),
				IsExtension: proto.Bool(true),
			}
			if err := decode(&msg); err == nil {
				t.Error("expected an error for a missing required field")
			}
			if msg.NamePart != nil || msg.IsExtension != nil {
				t.Errorf("expected a cleared message, got %v", msg)
			}
		})
	}
}
