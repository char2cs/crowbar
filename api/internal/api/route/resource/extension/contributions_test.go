package extension_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func TestContributionsCarryTheStreamCursor(t *testing.T) {
	tests := []struct {
		name     string
		snapshot registry.Snapshot
		want     []string
	}{
		{
			name:     "empty registry still answers a cursor",
			snapshot: registry.Snapshot{Revision: 9},
			want:     []string{`"cursor":9`, `"extensions":[]`},
		},
		{
			name:     "entry carries name, digest and its surfaces",
			snapshot: gitSnapshot(),
			want:     []string{`"cursor":3`, `"id":"git"`, `"name":"Git"`, `"uiDigest":"abc"`, `"slots":["git.badge"]`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig()
			r.reader.snapshot = tt.snapshot

			rec := r.serve(t, http.MethodGet, "/extensions/contributions", "")

			require.Equal(t, http.StatusOK, rec.Code)
			requireContainsAll(t, rec.Body.String(), tt.want)
		})
	}
}

func gitSnapshot() registry.Snapshot {
	entry := registry.Entry{ID: "git", Name: "Git", UIDigest: "abc"}
	entry.Contributions.Slots = []string{"git.badge"}
	return registry.Snapshot{Revision: 3, Entries: []registry.Entry{entry}}
}

func requireContainsAll(
	t *testing.T,
	body string,
	fragments []string,
) {
	t.Helper()
	for _, fragment := range fragments {
		require.Contains(t, body, fragment)
	}
}
