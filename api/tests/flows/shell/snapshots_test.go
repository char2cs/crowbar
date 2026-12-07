package shell_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

type snapshotCase struct {
	name    string
	reply   shell.Reply
	err     error
	want    []variant.Element
	wantErr bool
}

func checkSnapshot(
	t *testing.T,
	tc snapshotCase,
) {
	t.Helper()
	got, err := shell.NewSnapshots(&stubCaller{reply: tc.reply, err: tc.err}).Snapshot(context.Background())
	if tc.wantErr {
		require.Error(t, err)
		return
	}
	require.NoError(t, err)
	require.Equal(t, tc.want, got)
}

func TestSnapshotsDecodeTheElements(t *testing.T) {
	tests := []snapshotCase{
		{
			name:  "elements",
			reply: shell.Reply{Elements: []byte(`[{"id":"tab-1","text":"Chat","states":["selected"]},{"id":"send","text":"Send","states":[]}]`)},
			want:  []variant.Element{{ID: "tab-1", Text: "Chat", States: []string{"selected"}}, {ID: "send", Text: "Send", States: []string{}}},
		},
		{name: "none", reply: shell.Reply{Elements: []byte(`[]`)}, want: []variant.Element{}},
		{name: "refused", err: errDriver, wantErr: true},
		{name: "not a list", reply: shell.Reply{Elements: []byte(`{}`)}, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkSnapshot(t, tc)
		})
	}
}
