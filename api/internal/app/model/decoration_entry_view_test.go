package model_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model"
)

func TestDecorationEntryViewEncodes(t *testing.T) {
	tests := []struct {
		name string
		view model.DecorationEntryView
		want string
	}{
		{
			"file badges",
			model.DecorationEntryView{
				Owner:      "git",
				Space:      "s1",
				TargetKind: "file",
				TargetID:   "a.go",
				Surface:    "row.badges",
				Items:      json.RawMessage(`[{"kind":"badge","data":{"text":"M"}}]`),
			},
			`{"owner":"git","space":"s1","targetKind":"file","targetId":"a.go","surface":"row.badges","items":[{"kind":"badge","data":{"text":"M"}}]}`,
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
