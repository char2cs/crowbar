package crossrule_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/crossrule"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
)

func TestRunWorkspaces(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{
			name:  "root workspace joins folders",
			files: map[string]string{"go.work": "go 1.26\n", "api/go.mod": "module a\n"},
			want:  []string{"go.work:1  rule 16  go.work joins top-level folders"},
		},
		{
			name:  "use leaving the folder",
			files: map[string]string{"api/go.work": "go 1.26\n\nuse (\n\t./\n\t../app\n)\n"},
			want:  []string{"api/go.work:5  rule 16  reaches ../app outside its top-level folder"},
		},
		{
			name:  "use inside the folder",
			files: map[string]string{"api/go.work": "go 1.26\n\nuse ./\nuse ./tools\n"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertFindings(t, test.files, test.want)
		})
	}
}

func assertFindings(
	t *testing.T,
	files map[string]string,
	want []string,
) {
	t.Helper()
	root := writeTree(t, files)
	t.Chdir(root)
	findings, err := crossrule.Run([]string{"."})
	if err != nil {
		t.Fatal(err)
	}
	if got := finding.Strings(findings); !slices.Equal(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}
