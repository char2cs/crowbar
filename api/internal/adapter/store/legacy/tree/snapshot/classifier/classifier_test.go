package classifier

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
)

func epoch() time.Time {
	return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
}

func classOf(
	snap snapshot.Snapshot,
	id string,
) (
	class snapshot.Class,
) {
	for _, row := range snap.Rows {
		if row.ID == id {
			return row.Class
		}
	}
	return ""
}

func fateOf(
	snap snapshot.Snapshot,
	id string,
) (
	fate snapshot.Fate,
) {
	for _, row := range snap.Rows {
		if row.ID == id {
			return row.Fate
		}
	}
	return ""
}

func baseHome() snapshot.Home {
	return snapshot.Home{
		Projects: []legacy.Project{{ID: "p1", Path: "/code/p1"}},
		Workspaces: []legacy.Workspace{
			{ID: "home1", ProjectID: "p1", Kind: legacy.KindHome, CreatedAt: epoch()},
		},
		Repos: []legacy.Repository{{ID: "r1", ProjectID: "p1", Path: "/code/p1/r1"}},
		Nodes: []tree.Node{{ID: "r1", Kind: tree.KindRepo}},
	}
}

func TestClassify_WorkspaceShapes(t *testing.T) {
	tests := []struct {
		name      string
		workspace legacy.Workspace
		parent    string
		want      snapshot.Class
	}{
		{"provisioned_workspace", legacy.Workspace{Provisioning: legacy.Provisioned}, "r1", snapshot.ClassProvisioned},
		{"default checkout", legacy.Workspace{IsDefault: true, Provisioning: legacy.Shared}, "r1", snapshot.ClassDefaultCheckout},
		{"held placeholder", legacy.Workspace{Provisioning: legacy.Placeholder, HeldByPath: "/other"}, "r1", snapshot.ClassHeldPlaceholder},
		{"unheld placeholder", legacy.Workspace{Provisioning: legacy.Placeholder}, "r1", snapshot.ClassUnheldPlaceholder},
		{"deleted tombstone", legacy.Workspace{Status: legacy.StatusDeleted}, "r1", snapshot.ClassDeletedWorkspace},
		{"under a chat", legacy.Workspace{Provisioning: legacy.Provisioned}, "c1", snapshot.ClassWorkspaceUnderChat},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := baseHome()
			tt.workspace.ID, tt.workspace.ProjectID, tt.workspace.RepositoryID = "w1", "p1", "r1"
			h.Workspaces = append(h.Workspaces, tt.workspace)
			h.Chats = []tree.Chat{{ID: "c1", Workspace: "home1"}}
			h.Nodes = append(h.Nodes, tree.Node{ID: "w1", Kind: tree.KindWorkspace, ParentID: tt.parent})

			got := Classify(h)

			assert.Equal(t, tt.want, classOf(got, "w1"))
			assert.Equal(t, snapshot.FatePlaced, fateOf(got, "w1"))
		})
	}
}
