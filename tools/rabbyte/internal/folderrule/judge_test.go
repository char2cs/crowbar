package folderrule_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/folderrule"
)

func TestJudge(t *testing.T) {
	tests := []struct {
		name   string
		counts map[string]int
		module string
		want   string
	}{
		{name: "crowded", counts: map[string]int{"a": 7}, want: "holds 7 source files"},
		{name: "limit", counts: map[string]int{"a": 6}},
		{name: "single file", counts: map[string]int{"a": 1}, want: "single source file"},
		{name: "grouping parent", counts: map[string]int{"a/b": 2}, want: "groups sub-folders"},
		{name: "module root parent", counts: map[string]int{"a/b": 2}, module: "a"},
		{name: "internal parent", counts: map[string]int{"internal/b": 2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertJudged(t, folderrule.Judge(".", tt.counts, moduleAt(tt.module)), tt.want)
		})
	}
}

func moduleAt(module string) func(dir string) bool {
	return func(dir string) bool {
		return dir == module
	}
}

func assertJudged(
	t *testing.T,
	findings []finding.Finding,
	want string,
) {
	t.Helper()
	var messages []string
	for _, found := range findings {
		messages = append(messages, found.Message)
	}
	joined := strings.Join(messages, "\n")
	if want == "" && joined != "" {
		t.Errorf("got %v want none", findings)
	}
	if !strings.Contains(joined, want) {
		t.Errorf("got %v want %q", findings, want)
	}
}
