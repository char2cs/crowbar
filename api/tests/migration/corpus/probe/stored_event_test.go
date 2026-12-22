package probe_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"
)

func TestStoredEventsDecodeTheirPatchedFields(t *testing.T) {
	t.Parallel()
	home, _ := probe.Small(t)

	events := probe.StoredEvents(t, probe.StateFile(home, "events", "tree.db"))

	require.NotEmpty(t, events)
	require.NotEmpty(t, events[0].Name)
	require.NotNil(t, probe.PatchedField(t, events[0], "/nodes"))
	require.Nil(t, probe.PatchedField(t, events[0], "/absent"))
}
