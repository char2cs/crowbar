package model_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/model"
)

func TestFileChangeType_WireValues(t *testing.T) {
	cases := []struct {
		name       string
		changeType model.FileChangeType
		want       string
	}{
		{name: "created", changeType: model.FileChangeCreated, want: "created"},
		{name: "modified", changeType: model.FileChangeModified, want: "modified"},
		{name: "deleted", changeType: model.FileChangeDeleted, want: "deleted"},
		{name: "renamed", changeType: model.FileChangeRenamed, want: "renamed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := json.Marshal(model.FileChange{Type: tc.changeType, Path: "p"})
			require.NoError(t, err)
			assert.JSONEq(t, `{"type":"`+tc.want+`","authority":"","path":"p"}`, string(got))
		})
	}
}
