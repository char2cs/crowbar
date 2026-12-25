package folderrule_test

import "testing"

func TestRunCountsOnlySourceSuffixes(t *testing.T) {
	tests := []struct {
		name   string
		dir    string
		suffix string
		want   int
	}{
		{name: "go over the limit", dir: "pkg", suffix: ".go", want: 1},
		{name: "ts over the limit", dir: "web", suffix: ".ts", want: 1},
		{name: "tsx over the limit", dir: "web", suffix: ".tsx", want: 1},
		{name: "rust over the limit", dir: "src", suffix: ".rs", want: 1},
		{name: "swift over the limit", dir: "Sources", suffix: ".swift", want: 1},
		{name: "markdown is not source", dir: "docs", suffix: ".md"},
		{name: "vendored terminal is skipped", dir: "third_party/x-vt/src", suffix: ".go"},
		{name: "external gradient crate is skipped", dir: "app/desktop/crates/gradient/src", suffix: ".rs"},
		{name: "external themepicker crate is skipped", dir: "app/desktop/crates/themepicker/src", suffix: ".rs"},
		{name: "hidden folders are skipped", dir: ".cache", suffix: ".go"},
		{name: "fixtures are skipped", dir: "testdata", suffix: ".go"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertFindings(t, tt.dir, numbered(8, tt.suffix), tt.want)
		})
	}
}
