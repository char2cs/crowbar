package folderrule_test

import "testing"

func TestRunCountsTestOnlyFolders(t *testing.T) {
	tests := []struct {
		name   string
		dir    string
		suffix string
		count  int
		want   int
	}{
		{name: "go tests at the limit", dir: "pkg", suffix: "_test.go", count: 6},
		{name: "go tests over the limit", dir: "pkg", suffix: "_test.go", count: 7, want: 1},
		{name: "ts tests over the limit", dir: "web", suffix: ".test.ts", count: 7, want: 1},
		{name: "tsx tests over the limit", dir: "web", suffix: ".test.tsx", count: 7, want: 1},
		{name: "mirror test folder over the limit", dir: "web/__tests__", suffix: ".ts", count: 7, want: 1},
		{name: "mirror fixtures folder over the limit", dir: "web/__tests__/__fixtures__", suffix: ".ts", count: 7, want: 1},
		{name: "rust integration tests over the limit", dir: "crate/tests", suffix: ".rs", count: 7, want: 1},
		{name: "rust integration tests at the limit", dir: "crate/tests", suffix: ".rs", count: 6},
		{name: "swift tests over the limit", dir: "app/Tests", suffix: ".swift", count: 7, want: 1},
		{name: "go tests tree over the limit", dir: "api/tests", suffix: ".go", count: 7, want: 1},
		{name: "git extension tests tree over the limit", dir: "extensions/git/tests", suffix: ".go", count: 7, want: 1},
		{name: "go tests tree at the limit", dir: "api/tests", suffix: ".go", count: 6},
		{name: "script files are never counted", dir: "web/__tests__", suffix: ".mjs", count: 7},
		{name: "shell files are never counted", dir: "api/tests", suffix: ".sh", count: 7},
		{name: "ts in a folder called tests is a source", dir: "tests", suffix: ".ts", count: 7, want: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertFindings(t, tt.dir, numbered(tt.count, tt.suffix), tt.want)
		})
	}
}

func TestRunKeepsTestsOutOfSourceFolders(t *testing.T) {
	names := append(numbered(6, ".go"), numbered(6, "_test.go")...)
	assertFindings(t, "pkg", names, 0)
}
