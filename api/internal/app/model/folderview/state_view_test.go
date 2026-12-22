package folderview_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model/folderview"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func TestFolderStateViewOf(t *testing.T) {
	tests := []struct {
		name   string
		source folder.State
		want   folderview.StateView
	}{
		{"ready", folder.Ready(), folderview.StateView{Kind: "ready"}},
		{"busy", folder.Busy("op1"), folderview.StateView{Kind: "busy", Operation: "op1"}},
		{"failed", folder.Failed("gone"), folderview.StateView{Kind: "failed", Reason: "gone"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, folderview.StateViewOf(tc.source))
		})
	}
}
