package decorationview_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/decorationview"
)

func TestDecorationSnapshotViewEncodes(t *testing.T) {
	tests := []struct {
		name string
		view decorationview.SnapshotView
		want string
	}{
		{
			"empty",
			decorationview.SnapshotView{Revision: 4, Entries: []decorationview.EntryView{}},
			`{"revision":4,"entries":[]}`,
		},
		{
			"one entry",
			decorationview.SnapshotView{
				Revision: 7,
				Entries: []decorationview.EntryView{
					{
						Owner:      "git",
						Space:      "s1",
						TargetKind: "thread",
						TargetID:   "t1",
						Surface:    "row.subtitle",
						Items:      json.RawMessage(`[]`),
					},
				},
			},
			`{"revision":7,"entries":[{"owner":"git","space":"s1","targetKind":"thread","targetId":"t1","surface":"row.subtitle","items":[]}]}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := json.Marshal(tc.view)

			require.NoError(t, err)
			assert.JSONEq(t, tc.want, string(got))
		})
	}
}
