package channel_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/variant/channel"
)

const (
	ownedRow      = `{"t":"entity","scope":"s","kind":"chat","id":"3","data":{"repoId":"r"}}`
	row1          = `{"t":"entity","scope":"s","kind":"thread","id":"1","data":{"projectId":"p"}}`
	row2          = `{"t":"entity","scope":"s","kind":"thread","id":"2","data":{"repoId":"r"}}`
	goneRow1      = `{"t":"entity","scope":"s","kind":"thread","id":"1","gone":true}`
	goneRow2      = `{"t":"entity","scope":"s","kind":"thread","id":"2","gone":true}`
	otherScope1   = `{"t":"entity","scope":"o","kind":"thread","id":"1"}`
	synced        = `{"t":"synced","scope":"s"}`
	syncedUnreadR = `{"t":"synced","scope":"s","unread":["r"]}`
	resubscribe   = ""
)

func TestKnownRowsReportsARowTheNextSnapshotLeavesOut(t *testing.T) {
	tests := []struct {
		name   string
		frames []string
		want   []string
	}{
		{name: "first snapshot", frames: []string{row1, synced}, want: []string{row1, synced}},
		{name: "left out after a resubscribe", frames: []string{row1, row2, synced, resubscribe, row2, synced}, want: []string{row1, row2, synced, row2, goneRow1, synced}},
		{name: "listed again", frames: []string{row1, synced, resubscribe, row1, synced}, want: []string{row1, synced, row1, synced}},
		{name: "already reported gone", frames: []string{row1, goneRow1, resubscribe, synced}, want: []string{row1, goneRow1, synced}},
		{name: "reported once", frames: []string{row1, resubscribe, synced, resubscribe, synced}, want: []string{row1, goneRow1, synced, synced}},
		{name: "unread owner keeps the rows it owns", frames: []string{row1, ownedRow, resubscribe, syncedUnreadR}, want: []string{row1, ownedRow, goneRow1, syncedUnreadR}},
		{name: "unread owner of a kind it does not own", frames: []string{row2, resubscribe, syncedUnreadR}, want: []string{row2, goneRow2, syncedUnreadR}},
		{name: "still held by another scope", frames: []string{row1, otherScope1, resubscribe, synced}, want: []string{row1, otherScope1, synced}},
		{name: "two left out in a stable order", frames: []string{row2, row1, resubscribe, synced}, want: []string{row2, row1, goneRow1, goneRow2, synced}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			requireFrames(t, tc.want, replayed(t, tc.frames))
		})
	}
}

func requireFrames(
	t *testing.T,
	want []string,
	got []client.Frame,
) {
	t.Helper()
	require.Len(t, got, len(want))
	for index, raw := range want {
		require.JSONEq(t, raw, string(got[index].Raw), "frame %d", index)
	}
}

func replayed(
	t *testing.T,
	frames []string,
) (
	got []client.Frame,
) {
	t.Helper()
	rows := channel.NewKnownRows()
	for _, raw := range frames {
		if raw == resubscribe {
			rows.Resubscribed()
			continue
		}
		frame, err := client.ParseFrame([]byte(raw))
		require.NoError(t, err)
		observed, err := rows.Observe(frame)
		require.NoError(t, err)
		got = append(got, observed...)
	}
	return got
}

func TestKnownRowsRefusesAFrameItCannotRead(t *testing.T) {
	_, err := channel.NewKnownRows().Observe(client.Frame{Raw: json.RawMessage(`{"scope":1}`)})

	require.Error(t, err)
}
