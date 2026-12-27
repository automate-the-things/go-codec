package codec

import (
	"slices"
	"strings"
	"testing"
)

func TestRegisterCodec(t *testing.T) {
	// Register a test codec
	testCodec := Type("test_codec")
	RegisterCodec(testCodec)

	// Should be supported
	if !IsSupported(testCodec) {
		t.Errorf("Expected test codec to be supported after registration")
	}

	// Should appear in SupportedCodecs
	supported := SupportedCodecs()
	found := false
	for _, c := range supported {
		if c == testCodec {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Expected test codec to appear in SupportedCodecs()")
	}
}

func TestSupportedCodecs_Sorted(t *testing.T) {
	registered := []Type{"sort_f", "sort_b", "sort_h", "sort_d", "sort_a", "sort_g", "sort_c", "sort_e"}
	for _, c := range registered {
		RegisterCodec(c)
	}

	supported := SupportedCodecs()
	for _, c := range registered {
		if !slices.Contains(supported, c) {
			t.Errorf("SupportedCodecs() = %v, want it to contain %q", supported, c)
		}
	}
	if !slices.IsSorted(supported) {
		t.Errorf("SupportedCodecs() = %v, want sorted order", supported)
	}
}

func TestIsSupported_Unsupported(t *testing.T) {
	// An unknown codec type should not be supported
	if IsSupported("unknown") {
		t.Error("Expected 'unknown' codec to not be supported")
	}
}

func TestRootPackageRegistersNoBuiltinCodec(t *testing.T) {
	// Codecs register from their own package's init(), so a program that
	// imports only the root package (as this test binary does) has none of
	// the built-in codecs registered.
	for _, c := range []Type{JSON, YAML, TOML, MsgPack, BSON, CBOR, ProtoBuf} {
		if IsSupported(c) {
			t.Errorf("IsSupported(%q) = true, but no codec package is imported", c)
		}
	}

	// Get currently registered codecs
	supported := SupportedCodecs()

	// Just verify the mechanism works - list what's registered
	t.Logf("Currently registered codecs: %v", supported)

	// If we registered a test codec above, it should still be there
	if !IsSupported("test_codec") {
		t.Error("Expected test_codec to still be registered from TestRegisterCodec")
	}
}

func TestErrCodecNotSupported(t *testing.T) {
	err := ErrCodecNotSupported{CodecType: JSON}
	msg := err.Error()

	if msg == "" {
		t.Error("Expected non-empty error message")
	}

	if !strings.HasPrefix(msg, "codec: ") {
		t.Errorf("Error message should start with %q, got: %s", "codec: ", msg)
	}

	if want := `codec: "json" is not supported in this build`; !strings.HasPrefix(msg, want) {
		t.Errorf("Error message should start with %q, got: %s", want, msg)
	}

	// The rest must hold for an unregistered type and for a registered custom type.
	for _, want := range []string{
		"a built-in format needs its package under github.com/jeremyhahn/go-codec/pkg imported",
		"pkg/factory creates only the built-in formats",
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("Error message should contain %q, got: %s", want, msg)
		}
	}

	// Should contain the codec type
	if !contains(msg, string(JSON)) {
		t.Errorf("Error message should contain codec type %q, got: %s", JSON, msg)
	}
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
