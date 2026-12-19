package match_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/testutil"
)

func TestIgnoredDirectoriesAreNotEntered(t *testing.T) {
	tests := []testutil.PatternCase{
		{
			Name:     "ignored directories are not entered",
			Checkout: testutil.Repo(),
			Files:    map[string]string{testutil.RepoRoot + "/.gitignore": "build/\n", testutil.RepoRoot + "/build/.gitignore": "x\n"},
			Want:     []string{"build/", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "nested patterns skip nested directories",
			Checkout: testutil.Repo(),
			Files:    map[string]string{testutil.RepoRoot + "/sub/.gitignore": "build/\n", testutil.RepoRoot + "/sub/build/.gitignore": "x\n", testutil.RepoRoot + "/sub/deep/build/.gitignore": "y\n"},
			Want:     []string{"/sub/**/build/", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "double star patterns skip directories at any depth",
			Checkout: testutil.Repo(),
			Files:    map[string]string{testutil.RepoRoot + "/.gitignore": "**/target/\n", testutil.RepoRoot + "/a/b/target/.gitignore": "x\n"},
			Want:     []string{"**/target/", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "trailing double star matches everything below",
			Checkout: testutil.Repo(),
			Files:    map[string]string{testutil.RepoRoot + "/.gitignore": "/gen/**\n", testutil.RepoRoot + "/gen/a/.gitignore": "x\n"},
			Want:     []string{"/gen/**", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "negation re-includes a directory",
			Checkout: testutil.Repo(),
			Files:    map[string]string{testutil.RepoRoot + "/.gitignore": "out\n!out\n", testutil.RepoRoot + "/out/.gitignore": "x\n"},
			Want:     []string{"out", "!out", "/out/**/x", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "git directory is not entered",
			Checkout: testutil.Repo(),
			Files:    map[string]string{testutil.RepoRoot + "/.git/.gitignore": "x\n"},
			Want:     []string{"!/.git/", "!/.git/**"},
		},
	}
	for _, test := range tests {
		t.Run(test.Name, test.Run)
	}
}
