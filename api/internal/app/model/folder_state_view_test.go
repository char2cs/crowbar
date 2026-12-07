package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func TestFolderStateViewOf(t *testing.T) {
	tests := []struct {
		name   string
		source folder.State
		want   model.FolderStateView
	}{
		{"ready", folder.Ready(), model.FolderStateView{Kind: "ready"}},
		{"busy", folder.Busy("op1"), model.FolderStateView{Kind: "busy", Operation: "op1"}},
		{"failed", folder.Failed("gone"), model.FolderStateView{Kind: "failed", Reason: "gone"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, model.FolderStateViewOf(tc.source))
		})
	}
}
