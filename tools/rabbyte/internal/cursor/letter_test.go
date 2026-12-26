package cursor_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"
)

func requireLetter(
	t *testing.T,
	char byte,
) {
	t.Helper()
	if !cursor.IsLetter(char) {
		t.Errorf("IsLetter(%q) = false", char)
	}
}

func requireNotLetter(
	t *testing.T,
	char byte,
) {
	t.Helper()
	if cursor.IsLetter(char) {
		t.Errorf("IsLetter(%q) = true", char)
	}
}

func TestIsLetter(t *testing.T) {
	for _, char := range []byte("qQaZ") {
		t.Run(string(char), func(t *testing.T) {
			requireLetter(t, char)
		})
	}
}

func TestIsLetterRejectsOtherBytes(t *testing.T) {
	for _, char := range []byte{'7', '_', '$', 0xC3, 0} {
		t.Run(string(rune(char)), func(t *testing.T) {
			requireNotLetter(t, char)
		})
	}
}
