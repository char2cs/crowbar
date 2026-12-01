package domain_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestWorkspaceKindConstants(t *testing.T) {
	require.Equal(t, domain.WorkspaceKindGit, domain.WorkspaceKind("git"))
	require.Equal(t, domain.WorkspaceKindHome, domain.WorkspaceKind("home"))
}

func TestWorkspaceKindDefaultsToGit(t *testing.T) {
	ws := domain.Workspace{}
	require.Equal(t, domain.WorkspaceKind(""), ws.Kind)
}

func TestWorkspaceRepositoryDir(t *testing.T) {
	provisioned := domain.Workspace{WorktreePath: "/repo/x", Provisioning: domain.WorkspaceProvisioned}
	dir, err := provisioned.RepositoryDir()
	require.NoError(t, err)
	require.Equal(t, "/repo/x", dir)

	for name, ws := range map[string]domain.Workspace{
		"home": {
			Kind: domain.WorkspaceKindHome, WorktreePath: "/home/project", Provisioning: domain.WorkspaceShared,
		},
		"placeholder": {Branch: "feature/held", Provisioning: domain.WorkspacePlaceholder},
		"no path":     {Provisioning: domain.WorkspaceProvisioned},
	} {
		t.Run(name, func(t *testing.T) {
			dir, err := ws.RepositoryDir()
			require.ErrorIs(t, err, domain.ErrNoRepository)
			require.Empty(t, dir)
		})
	}
}

func TestWorkspaceNoRepositoryIsAConflict(t *testing.T) {
	_, err := domain.Workspace{Kind: domain.WorkspaceKindHome}.RepositoryDir()
	require.Equal(t, problem.Conflict, problem.CodeOf(err))
}
