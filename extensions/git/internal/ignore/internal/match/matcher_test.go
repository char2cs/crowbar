package match_test

import (
	"testing"
)

func TestIgnoredDirectoriesAreNotEntered(t *testing.T) {
	tests := []PatternCase{
		{
			Name:     "ignored directories are not entered",
			Checkout: Repo(),
			Files:    map[string]string{RepoRoot + "/.gitignore": "build/\n", RepoRoot + "/build/.gitignore": "x\n"},
			Want:     []string{"build/", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "nested patterns skip nested directories",
			Checkout: Repo(),
			Files:    map[string]string{RepoRoot + "/sub/.gitignore": "build/\n", RepoRoot + "/sub/build/.gitignore": "x\n", RepoRoot + "/sub/deep/build/.gitignore": "y\n"},
			Want:     []string{"/sub/**/build/", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "double star patterns skip directories at any depth",
			Checkout: Repo(),
			Files:    map[string]string{RepoRoot + "/.gitignore": "**/target/\n", RepoRoot + "/a/b/target/.gitignore": "x\n"},
			Want:     []string{"**/target/", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "trailing double star matches everything below",
			Checkout: Repo(),
			Files:    map[string]string{RepoRoot + "/.gitignore": "/gen/**\n", RepoRoot + "/gen/a/.gitignore": "x\n"},
			Want:     []string{"/gen/**", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "negation re-includes a directory",
			Checkout: Repo(),
			Files:    map[string]string{RepoRoot + "/.gitignore": "out\n!out\n", RepoRoot + "/out/.gitignore": "x\n"},
			Want:     []string{"out", "!out", "/out/**/x", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "git directory is not entered",
			Checkout: Repo(),
			Files:    map[string]string{RepoRoot + "/.git/.gitignore": "x\n"},
			Want:     []string{"!/.git/", "!/.git/**"},
		},
	}
	for _, test := range tests {
		t.Run(test.Name, func(t *testing.T) { test.Run(t) })
	}
}
