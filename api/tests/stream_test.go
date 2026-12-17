//go:build integration

package tests

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/stream"
)

func isReady(f stream.Frame) bool { return f.T == stream.FrameReady }

func isSynced(scope string) func(stream.Frame) bool {
	return func(f stream.Frame) bool { return f.T == stream.FrameSynced && f.Scope == scope }
}

type sidebarEntity struct {
	ID        string `json:"id"`
	ProjectID string `json:"projectId"`
	RepoID    string `json:"repoId"`
	ParentID  string `json:"parentId"`
	Name      string `json:"name"`
}

func entityIn(t *testing.T, f stream.Frame) sidebarEntity {
	t.Helper()
	var e sidebarEntity
	require.NoError(t, json.Unmarshal(f.Data, &e))
	return e
}

func sidebarSnapshot(t *testing.T, c *streamClient) map[string]sidebarEntity {
	t.Helper()
	c.Sub(t, "projects", 0)
	got := map[string]sidebarEntity{}
	c.Next(t, func(f stream.Frame) bool {
		if f.T == stream.FrameEntity && f.Kind != string(stream.KindOperation) {
			got[f.Kind+"/"+f.ID] = entityIn(t, f)
		}
		return isSynced("projects")(f)
	})
	return got
}
