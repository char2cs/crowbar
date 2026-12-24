package view_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/view"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/wire"
	"github.com/char2cs/crowbar/api/tests/flows/variant/observe"
)

type snapshotCase struct {
	name    string
	reply   string
	err     error
	want    []observe.Element
	wantErr bool
}

func checkSnapshot(
	t *testing.T,
	tc snapshotCase,
) {
	t.Helper()
	var reply wire.Reply
	if tc.reply != "" {
		require.NoError(t, json.Unmarshal([]byte(tc.reply), &reply))
	}
	got, err := view.NewSnapshots(&double.StubCaller{Reply: reply, Err: tc.err}).Snapshot(context.Background())
	if tc.wantErr {
		require.Error(t, err)
		return
	}
	require.NoError(t, err)
	require.Equal(t, tc.want, got)
}

func TestSnapshotsDecodeTheDriversState(t *testing.T) {
	tests := []snapshotCase{
		{
			name: "state",
			reply: `{"id":1,"status":"snapshot","screen":"spaces-failed","theme":"light",
				"spaces":[{"id":"s1","name":"Crowbar","active":true}],"tree":[],"tabs":[],
				"toasts":[{"text":"Down","kind":"error"}],
				"modal":{"name":"name-prompt","fields":[{"name":"name","value":"logs"}]}}`,
			want: []observe.Element{
				{ID: "screen", Text: "spaces-failed", States: []string{}},
				{ID: "theme", Text: "light", States: []string{}},
				{ID: "space:s1", Text: "Crowbar", States: []string{"selected"}},
				{ID: "toast:0", Text: "Down", States: []string{"error"}},
				{ID: "toast-said:Down", Text: "Down", States: []string{"error"}},
				{ID: "modal", Text: "name-prompt", States: []string{}},
				{ID: "modal-field:name", Text: "logs", States: []string{}},
			},
		},
		{name: "refused", err: double.ErrDriver, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkSnapshot(t, tc)
		})
	}
}
