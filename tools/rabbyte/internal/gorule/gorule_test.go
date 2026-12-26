package gorule_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

func ruleNumbers(
	t *testing.T,
	sources map[string]string,
) (rules []int) {
	t.Helper()
	pkg := source.NewPackage("dir", ruletest.ParseFiles(t, sources))
	for _, found := range gorule.Run([]*source.Package{pkg}) {
		rules = append(rules, found.Rule)
	}
	return rules
}

func assertRules(
	t *testing.T,
	sources map[string]string,
	want []int,
) {
	t.Helper()
	got := ruleNumbers(t, sources)
	if !slices.Equal(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func TestRun(t *testing.T) {
	tests := []struct {
		name    string
		sources map[string]string
		want    []int
	}{
		{
			name:    "clean package",
			sources: map[string]string{"vault.go": "package vault\n\ntype Vault struct{}\n"},
			want:    nil,
		},
		{
			name:    "findings are sorted by line then rule",
			sources: map[string]string{"a.go": "package p\n\nfunc f(a int, b int) {\n\tif a > 0 {\n\t} else {\n\t}\n}\n"},
			want:    []int{42, 1, 3},
		},
		{
			name:    "bool parameters are reported",
			sources: map[string]string{"vault.go": "package vault\n\nfunc open(forced bool) {}\n"},
			want:    []int{42, 33},
		},
		{
			name: "package and file rules combine",
			sources: map[string]string{
				"a.go":      "package utils\n\nvar x = 1\n",
				"a_test.go": "package utils\n",
			},
			want: []int{21, 22, 24},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertRules(t, test.sources, test.want)
		})
	}
}
