package finding_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
)

func TestString(t *testing.T) {
	got := finding.Finding{Path: "a/b.go", Line: 7, Rule: 3, Message: "no else"}.String()
	want := "a/b.go:7  rule 3  no else"
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}
