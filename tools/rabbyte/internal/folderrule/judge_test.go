package folderrule_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/folderrule"
)

func TestJudge(t *testing.T) {
	tests := []struct {
		name    string
		sources map[string][]string
		module  string
		want    string
	}{
		{name: "crowded", sources: map[string][]string{"a": named(8)}, want: "holds 8 source files; at most 7"},
		{name: "limit", sources: map[string][]string{"a": named(7)}},
		{name: "single file", sources: map[string][]string{"a": named(1)}, want: "single source file"},
		{name: "grouping parent", sources: map[string][]string{"a/b": named(2)}, want: "groups sub-folders"},
		{name: "module root parent", sources: map[string][]string{"a/b": named(2)}, module: "a"},
		{name: "internal parent", sources: map[string][]string{"internal/b": named(2)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertJudged(t, folderrule.Judge(".", tt.sources, moduleAt(tt.module)), tt.want)
		})
	}
}

func named(count int) []string {
	return numbered(count, ".go")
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
