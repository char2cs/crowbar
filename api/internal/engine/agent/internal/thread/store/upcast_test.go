package store_test

import (
	"path/filepath"
	"testing"
	"time"

	modelstore "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/command"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	"github.com/char2cs/asynx"
	"github.com/char2cs/asynx/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/eventstore"
)

type legacyChat struct {
	ID                 string     `json:"id"`
	Type               string     `json:"type"`
	WorkspaceID        string     `json:"workspaceId"`
	OwnsWorkspace      bool       `json:"ownsWorkspace,omitempty"`
	RepoID             string     `json:"repoId,omitempty"`
	Title              string     `json:"title"`
	ParentID           string     `json:"parentId,omitempty"`
	Order              int        `json:"order,omitempty"`
	Working            bool       `json:"working,omitempty"`
	CurrentTurnStarted *time.Time `json:"currentTurnStarted,omitempty"`
	LastActivityAt     time.Time  `json:"lastActivityAt,omitempty"`
	AsyncWork          int        `json:"asyncWork"`
	LedgerCursor       int        `json:"ledgerCursor"`
}

type legacyEdit struct {
	id   string
	name string
	next func(legacyChat) legacyChat
}

func (e legacyEdit) EmitEvent(
	current *legacyChat,
) legacyChat {
	if current == nil {
		return e.next(legacyChat{})
	}
	return e.next(*current)
}

func (e legacyEdit) AggregateID() string        { return e.id }
func (e legacyEdit) EventName() string          { return e.name }
func (e legacyEdit) ShouldSnapshot() bool       { return false }
func (e legacyEdit) Validate(*legacyChat) error { return nil }

const (
	placementSchema = 1
	workspaceSchema = 2
)

func turnState(
	c legacyChat,
) legacyChat {
	at := time.Unix(200, 0).UTC()
	c.ParentID, c.Order = "f-1", 3
	c.Working, c.CurrentTurnStarted, c.LastActivityAt, c.AsyncWork, c.LedgerCursor = true, &at, at, 1, 4
	return c
}

func legacyEdits(
	id string,
	schema int,
) []legacyEdit {
	edits := []legacyEdit{
		{id, "agentchat.created." + id, func(legacyChat) legacyChat {
			return legacyChat{ID: id, Title: "Notes", Type: "chat", WorkspaceID: "ws-1", OwnsWorkspace: true, RepoID: "r-1"}
		}},
	}
	if schema == placementSchema {
		edits = append(edits, legacyEdit{id, "turn_started", turnState})
	}
	return append(edits, legacyEdit{id, "agentchat.title_set." + id, func(c legacyChat) legacyChat {
		c.Title = "Notes, renamed"
		return c
	}})
}

func writeLegacyHistory(
	t *testing.T,
	path string,
	id string,
	schema int,
) {
	t.Helper()
	ctx := t.Context()
	events, err := eventstore.NewEventStore(path)
	require.NoError(t, err)
	ax, err := asynx.New[legacyChat]().WithEventStore(events).WithSnapshotStore(store.NewSnapshots()).
		WithSchemaVersion(schema).Build()
	require.NoError(t, err)
	defer func() { require.NoError(t, ax.Shutdown(ctx)) }()
	for _, edit := range legacyEdits(id, schema) {
		_, err := ax.SendWait(ctx, edit)
		require.NoError(t, err)
	}
}

func TestRetiredFields_OldHistoryStillFolds(t *testing.T) {
	tests := []struct {
		name   string
		schema int
	}{
		{"schema 1 with placement and turn state", placementSchema},
		{"schema 2 with workspace and type", workspaceSchema},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "agent.db")
			writeLegacyHistory(t, path, fixture.ThreadID, tc.schema)

			h := fixture.OpenAt(t, path)

			loaded, err := h.Records.Load(t.Context(), fixture.ThreadID)
			require.NoError(t, err)
			assert.Equal(t, record.Record{ID: fixture.ThreadID, Title: "Notes, renamed"}, loaded)
			healed, err := h.Records.Get(t.Context(), fixture.ThreadID)
			require.NoError(t, err)
			assert.Equal(t, loaded, healed)
			_, err = h.Records.Apply(t.Context(), command.SetSelection{ThreadID: fixture.ThreadID, Model: "m"})
			require.NoError(t, err)
		})
	}
}

func TestSchemaVersion_FollowsDevelopsUpcasters(t *testing.T) {
	assert.Equal(t, 3, modelstore.SchemaVersion)
}
