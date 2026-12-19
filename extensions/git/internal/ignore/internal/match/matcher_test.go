package match_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/fake/world"
)

func TestIgnoredDirectoriesAreNotEntered(t *testing.T) {
	tests := []world.PatternCase{
		{
			Name:     "ignored directories are not entered",
			Checkout: world.Repo(),
			Files:    map[string]string{world.RepoRoot + "/.gitignore": "build/\n", world.RepoRoot + "/build/.gitignore": "x\n"},
			Want:     []string{"build/", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "nested patterns skip nested directories",
			Checkout: world.Repo(),
			Files:    map[string]string{world.RepoRoot + "/sub/.gitignore": "build/\n", world.RepoRoot + "/sub/build/.gitignore": "x\n", world.RepoRoot + "/sub/deep/build/.gitignore": "y\n"},
			Want:     []string{"/sub/**/build/", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "double star patterns skip directories at any depth",
			Checkout: world.Repo(),
			Files:    map[string]string{world.RepoRoot + "/.gitignore": "**/target/\n", world.RepoRoot + "/a/b/target/.gitignore": "x\n"},
			Want:     []string{"**/target/", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "trailing double star matches everything below",
			Checkout: world.Repo(),
			Files:    map[string]string{world.RepoRoot + "/.gitignore": "/gen/**\n", world.RepoRoot + "/gen/a/.gitignore": "x\n"},
			Want:     []string{"/gen/**", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "negation re-includes a directory",
			Checkout: world.Repo(),
			Files:    map[string]string{world.RepoRoot + "/.gitignore": "out\n!out\n", world.RepoRoot + "/out/.gitignore": "x\n"},
			Want:     []string{"out", "!out", "/out/**/x", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "git directory is not entered",
			Checkout: world.Repo(),
			Files:    map[string]string{world.RepoRoot + "/.git/.gitignore": "x\n"},
			Want:     []string{"!/.git/", "!/.git/**"},
		},
	}
	for _, test := range tests {
		t.Run(test.Name, func(t *testing.T) { test.Run(t) })
	}
}
