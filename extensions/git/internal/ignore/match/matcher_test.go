package match_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/fixture/collectfix"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/fixture/rootfix"
)

func TestIgnoredDirectoriesAreNotEntered(t *testing.T) {
	tests := []collectfix.PatternCase{
		{
			Name:     "ignored directories are not entered",
			Checkout: rootfix.Repo(),
			Files:    map[string]string{rootfix.RepoRoot + "/.gitignore": "build/\n", rootfix.RepoRoot + "/build/.gitignore": "x\n"},
			Want:     []string{"build/", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "nested patterns skip nested directories",
			Checkout: rootfix.Repo(),
			Files:    map[string]string{rootfix.RepoRoot + "/sub/.gitignore": "build/\n", rootfix.RepoRoot + "/sub/build/.gitignore": "x\n", rootfix.RepoRoot + "/sub/deep/build/.gitignore": "y\n"},
			Want:     []string{"/sub/**/build/", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "double star patterns skip directories at any depth",
			Checkout: rootfix.Repo(),
			Files:    map[string]string{rootfix.RepoRoot + "/.gitignore": "**/target/\n", rootfix.RepoRoot + "/a/b/target/.gitignore": "x\n"},
			Want:     []string{"**/target/", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "trailing double star matches everything below",
			Checkout: rootfix.Repo(),
			Files:    map[string]string{rootfix.RepoRoot + "/.gitignore": "/gen/**\n", rootfix.RepoRoot + "/gen/a/.gitignore": "x\n"},
			Want:     []string{"/gen/**", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "negation re-includes a directory",
			Checkout: rootfix.Repo(),
			Files:    map[string]string{rootfix.RepoRoot + "/.gitignore": "out\n!out\n", rootfix.RepoRoot + "/out/.gitignore": "x\n"},
			Want:     []string{"out", "!out", "/out/**/x", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "git directory is not entered",
			Checkout: rootfix.Repo(),
			Files:    map[string]string{rootfix.RepoRoot + "/.git/.gitignore": "x\n"},
			Want:     []string{"!/.git/", "!/.git/**"},
		},
	}
	for _, test := range tests {
		t.Run(test.Name, test.Run)
	}
}
