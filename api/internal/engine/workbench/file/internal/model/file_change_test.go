package model_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/model"
)

func TestFileChange_MarshalJSON(t *testing.T) {
	cases := []struct {
		name   string
		change model.FileChange
		want   string
	}{
		{
			name: "modified omits newPath",
			change: model.FileChange{
				Type:      model.FileChangeModified,
				Authority: domain.DocumentAuthorityHost,
				Path:      "a.md",
			},
			want: `{"type":"modified","authority":"host","path":"a.md"}`,
		},
		{
			name: "renamed carries newPath",
			change: model.FileChange{
				Type:      model.FileChangeRenamed,
				Authority: domain.DocumentAuthorityWorkspace,
				Path:      "a.md",
				NewPath:   "b.md",
			},
			want: `{"type":"renamed","authority":"workspace","path":"a.md","newPath":"b.md"}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := json.Marshal(tc.change)
			require.NoError(t, err)
			assert.JSONEq(t, tc.want, string(got))
		})
	}
}
