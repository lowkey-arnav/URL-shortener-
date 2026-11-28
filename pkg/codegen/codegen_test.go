package codegen

import (
	"strings"
	"testing"
)

func TestGenerateRandomShortCode_Length(t *testing.T) {
	if got := len(GenerateRandomShortCode(6)); got != 6 {
		t.Errorf("length = %d, want 6", got)
	}
}

func TestGenerateRandomShortCode_Charset(t *testing.T) {
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	for _, c := range GenerateRandomShortCode(100) {
		if !strings.ContainsRune(alphabet, c) {
			t.Errorf("invalid char = %q", c)
		}
	}
}
