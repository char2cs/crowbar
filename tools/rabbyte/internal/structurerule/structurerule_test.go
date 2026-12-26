package structurerule_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/structurerule"
)

func TestJudgeTable(t *testing.T) {
	tests := []struct {
		name string
		root string
		dirs []string
		want string
		each int
	}{
		{name: "transcript rows", root: ".", dirs: []string{"a/transcript/rows"}},
		{name: "testkit", root: ".", dirs: []string{"a/testkit"}},
		{name: "testdata other", root: ".", dirs: []string{"a/testdata/other"}},
		{name: "fixtures common", root: ".", dirs: []string{"a/__fixtures__/common"}},
		{name: "external crate", root: ".", dirs: []string{"app/desktop/crates/gradient/util"}},
		{name: "vendored", root: ".", dirs: []string{"api/third_party/x-vt/base"}},
		{name: "ancestor bucket", root: ".", dirs: []string{"a/role/x"}, want: "bucket", each: 1},
		{name: "root bucket", root: "x/common", dirs: []string{"x/common/a"}, want: "bucket", each: 1},
		{name: "similar name", root: ".", dirs: []string{"a/utilities", "a/commons"}},
		{name: "three internal", root: ".", dirs: []string{"api/internal/a/internal/b/internal/c"}},
		{name: "four internal", root: ".", dirs: []string{"api/internal/a/internal/b/internal/c/internal/d"}, want: "internal levels", each: 1},
		{name: "five internal reports once", root: ".", dirs: []string{"internal/a/internal/b/internal/c/internal/d/internal/e"}, want: "internal levels", each: 1},
		{name: "internal in root counts", root: "api/internal/a/internal", dirs: []string{"api/internal/a/internal/b/internal/c/internal/d"}, want: "internal levels", each: 1},
		{name: "plain tree", root: ".", dirs: []string{"api/internal/engine/agent"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			found := structurerule.Judge(tt.root, tt.dirs)
			assertMessages(t, found, tt.want)
			assertCount(t, found, tt.each)
		})
	}
}

func assertMessages(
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

func assertCount(
	t *testing.T,
	findings []finding.Finding,
	want int,
) {
	t.Helper()
	if len(findings) != want {
		t.Errorf("got %d findings %v want %d", len(findings), findings, want)
	}
}
