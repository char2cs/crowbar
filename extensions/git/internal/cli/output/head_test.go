package output_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli/output"
)

func TestHeadKeepsTheStart(t *testing.T) {
	head := output.NewHead(4)
	for _, chunk := range []string{"abc", "def", "g"} {
		if taken, err := head.Write([]byte(chunk)); err != nil || taken != len(chunk) {
			t.Fatalf("Write(%q) = %d, %v", chunk, taken, err)
		}
	}

	if head.String() != "abcd" {
		t.Fatalf("head = %q", head.String())
	}
}
