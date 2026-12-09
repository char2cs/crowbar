package ignore_test

import "testing"

func TestIgnoredDirectoriesAreNotEntered(t *testing.T) {
	tests := []patternCase{
		{
			name:     "ignored directories are not entered",
			checkout: repo(),
			files:    map[string]string{repoRoot + "/.gitignore": "build/\n", repoRoot + "/build/.gitignore": "x\n"},
			want:     []string{"build/", "!/.git/", "!/.git/**"},
		},
		{
			name:     "nested patterns skip nested directories",
			checkout: repo(),
			files:    map[string]string{repoRoot + "/sub/.gitignore": "build/\n", repoRoot + "/sub/build/.gitignore": "x\n", repoRoot + "/sub/deep/build/.gitignore": "y\n"},
			want:     []string{"/sub/**/build/", "!/.git/", "!/.git/**"},
		},
		{
			name:     "double star patterns skip directories at any depth",
			checkout: repo(),
			files:    map[string]string{repoRoot + "/.gitignore": "**/target/\n", repoRoot + "/a/b/target/.gitignore": "x\n"},
			want:     []string{"**/target/", "!/.git/", "!/.git/**"},
		},
		{
			name:     "trailing double star matches everything below",
			checkout: repo(),
			files:    map[string]string{repoRoot + "/.gitignore": "/gen/**\n", repoRoot + "/gen/a/.gitignore": "x\n"},
			want:     []string{"/gen/**", "!/.git/", "!/.git/**"},
		},
		{
			name:     "negation re-includes a directory",
			checkout: repo(),
			files:    map[string]string{repoRoot + "/.gitignore": "out\n!out\n", repoRoot + "/out/.gitignore": "x\n"},
			want:     []string{"out", "!out", "/out/**/x", "!/.git/", "!/.git/**"},
		},
		{
			name:     "git directory is not entered",
			checkout: repo(),
			files:    map[string]string{repoRoot + "/.git/.gitignore": "x\n"},
			want:     []string{"!/.git/", "!/.git/**"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}
