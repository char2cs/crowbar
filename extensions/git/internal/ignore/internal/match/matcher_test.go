package match_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/ignorefile"
)

func TestIgnoredDirectoriesAreNotEntered(t *testing.T) {
	tests := []ignorefile.PatternCase{
		{
			Name:     "ignored directories are not entered",
			Checkout: ignorefile.Repo(),
			Files:    map[string]string{ignorefile.RepoRoot + "/.gitignore": "build/\n", ignorefile.RepoRoot + "/build/.gitignore": "x\n"},
			Want:     []string{"build/", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "nested patterns skip nested directories",
			Checkout: ignorefile.Repo(),
			Files:    map[string]string{ignorefile.RepoRoot + "/sub/.gitignore": "build/\n", ignorefile.RepoRoot + "/sub/build/.gitignore": "x\n", ignorefile.RepoRoot + "/sub/deep/build/.gitignore": "y\n"},
			Want:     []string{"/sub/**/build/", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "double star patterns skip directories at any depth",
			Checkout: ignorefile.Repo(),
			Files:    map[string]string{ignorefile.RepoRoot + "/.gitignore": "**/target/\n", ignorefile.RepoRoot + "/a/b/target/.gitignore": "x\n"},
			Want:     []string{"**/target/", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "trailing double star matches everything below",
			Checkout: ignorefile.Repo(),
			Files:    map[string]string{ignorefile.RepoRoot + "/.gitignore": "/gen/**\n", ignorefile.RepoRoot + "/gen/a/.gitignore": "x\n"},
			Want:     []string{"/gen/**", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "negation re-includes a directory",
			Checkout: ignorefile.Repo(),
			Files:    map[string]string{ignorefile.RepoRoot + "/.gitignore": "out\n!out\n", ignorefile.RepoRoot + "/out/.gitignore": "x\n"},
			Want:     []string{"out", "!out", "/out/**/x", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "git directory is not entered",
			Checkout: ignorefile.Repo(),
			Files:    map[string]string{ignorefile.RepoRoot + "/.git/.gitignore": "x\n"},
			Want:     []string{"!/.git/", "!/.git/**"},
		},
	}
	for _, test := range tests {
		t.Run(test.Name, func(t *testing.T) { test.Run(t) })
	}
}
