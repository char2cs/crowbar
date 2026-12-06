package findingtest_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/findingtest"
)

func TestLines(t *testing.T) {
	findings := []finding.Finding{{Path: "root/a/b.go", Line: 2, Rule: 3, Message: "m"}}
	got := findingtest.Lines(findings, "root")
	want := []string{"a/b.go:2  rule 3  m"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}
