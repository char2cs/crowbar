package folderrule_test

import "testing"

func TestRunSkipsTestFiles(t *testing.T) {
	tests := []struct {
		name   string
		dir    string
		suffix string
		want   int
	}{
		{name: "go tests are not counted", dir: "pkg", suffix: "_test.go"},
		{name: "ts tests are not counted", dir: "web", suffix: ".test.ts"},
		{name: "tsx tests are not counted", dir: "web", suffix: ".test.tsx"},
		{name: "mirror test folders are not counted", dir: "web/__tests__", suffix: ".ts"},
		{name: "rust integration tests are not counted", dir: "crate/tests", suffix: ".rs"},
		{name: "swift tests are not counted", dir: "app/Tests", suffix: ".swift"},
		{name: "go tests tree is not counted", dir: "api/tests", suffix: ".go"},
		{name: "go in a nested tests dir is counted with its two grouping folders", dir: "api/internal/x/tests", suffix: ".go", want: 3},
		{name: "git extension go tests tree is not counted", dir: "extensions/git/tests", suffix: ".go"},
		{name: "ts in a folder called tests is counted", dir: "tests", suffix: ".ts", want: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertFindings(t, tt.dir, numbered(7, tt.suffix), tt.want)
		})
	}
}
