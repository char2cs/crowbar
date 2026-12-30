package raised_test

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/alarm"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/raised"
	alarmstore "github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/alarm"
	portfolder "github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
	portspace "github.com/char2cs/crowbar/api/internal/engine/extension/port/space"
	"github.com/char2cs/crowbar/api/internal/testutil/memory"
)

const demoID = extension.ID("demo")

type spaces struct {
	portspace.Reader
}

func (spaces) List(
	context.Context,
) (
	[]space.Space,
	error,
) {
	return []space.Space{{ID: "s1"}, {ID: "s2"}}, nil
}

type rows struct {
	portfolder.Lister
}

func (rows) List(
	_ context.Context,
	_ extension.ID,
	spaceID string,
) (
	[]folder.Folder,
	error,
) {
	if spaceID != "s1" {
		return nil, nil
	}
	return []folder.Folder{{ID: "f1"}}, nil
}

type identifiers struct{}

func (identifiers) New() string {
	return "r"
}

type quietZone struct{}

func (quietZone) Resolve(
	string,
) (
	time.Time,
	error,
) {
	return time.Time{}, nil
}

func (quietZone) Wall(
	time.Time,
) string {
	return ""
}

func (quietZone) Changed() <-chan struct{} {
	return nil
}

func TestNew_CrowbarStartedCoversRowsAndAlarms(t *testing.T) {
	events := raised.New(raised.Ports{
		Identifiers: identifiers{},
		Spaces:      spaces{},
		Folders:     rows{},
		Alarms:      memory.NewBackend(func(held alarmstore.Record) string { return held.ID }),
		Zone:        quietZone{},
		Now:         time.Now,
		Logger:      slog.New(slog.DiscardHandler),
	})
	require.NoError(t, events.Alarms.Set(t.Context(), demoID, "a", "s2", alarm.Moment{AtMs: 1}))

	require.NoError(t, events.Starts.Announce(t.Context(), demoID))

	told, err := events.Starts.Undelivered(t.Context(), demoID)
	require.NoError(t, err)
	assert.Len(t, told, 2)
	assert.Len(t, events.Keepers, 2)
}
