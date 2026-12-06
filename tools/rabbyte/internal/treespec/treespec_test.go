package treespec_test

import (
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/treespec"
)

func assertListed(
	t *testing.T,
	dir string,
) {
	t.Helper()
	if !slices.Contains(treespec.Directories(), dir) {
		t.Errorf("%q is not listed", dir)
	}
}

func assertUnlisted(
	t *testing.T,
	dir string,
) {
	t.Helper()
	if slices.Contains(treespec.Directories(), dir) {
		t.Errorf("%q is listed", dir)
	}
}

func TestDirectoriesAreCleanAndUnique(t *testing.T) {
	seen := make(map[string]bool)
	for _, dir := range treespec.Directories() {
		if dir != path.Clean(dir) || strings.HasPrefix(dir, "/") {
			t.Errorf("%q is not a clean relative path", dir)
		}
		if seen[dir] {
			t.Errorf("%q is listed twice", dir)
		}
		seen[dir] = true
	}
}

func TestDirectoriesNameTheRFCTree(t *testing.T) {
	tests := []struct {
		name string
		dir  string
	}{
		{name: "command", dir: "cmd/crowbar"},
		{name: "engine stage", dir: "internal/engine/agent/internal/thread"},
		{name: "sub-engine stage", dir: "internal/engine/extension/broker/internal/secret"},
		{name: "repository stage", dir: "internal/app/repository/folder/internal/command"},
		{name: "wit package", dir: "wit/crowbar-extension@1"},
		{name: "witbind", dir: "tools/witbind"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertListed(t, test.dir)
		})
	}
}

func TestDirectoriesOmitWhatTheRFCDoesNotName(t *testing.T) {
	tests := []struct {
		name string
		dir  string
	}{
		{name: "plural engine", dir: "internal/engine/agents"},
		{name: "flat develop usecases", dir: "internal/app/usecases"},
		{name: "unnamed stage", dir: "internal/engine/agent/internal/extra"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertUnlisted(t, test.dir)
		})
	}
}

func TestExcludedAreNotListed(t *testing.T) {
	for _, excluded := range treespec.Excluded() {
		assertUnlisted(t, excluded)
	}
}
