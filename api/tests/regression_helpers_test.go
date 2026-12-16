//go:build integration

package tests

import "testing"

func worktreePathOf(
	t *testing.T,
	h *harness,
	imported importedRepo,
) string {
	t.Helper()
	return workspaceWorktreePath(t, h, imported)
}
