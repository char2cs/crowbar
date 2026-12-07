package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func TestTreeThreadViewOf(t *testing.T) {
	tests := []struct {
		name      string
		thread    string
		placement folder.Placement
		want      model.TreeThreadView
	}{
		{"space level", "t1", folder.Placement{Order: 2}, model.TreeThreadView{Thread: "t1", Order: 2}},
		{"in a folder", "t1", folder.Placement{Folder: "f1"}, model.TreeThreadView{Thread: "t1", Folder: "f1"}},
		{
			"under a parent thread",
			"t2",
			folder.Placement{Folder: "f1", ParentThread: "t1"},
			model.TreeThreadView{Thread: "t2", Folder: "f1", ParentThread: "t1"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, model.TreeThreadViewOf(tc.thread, tc.placement))
		})
	}
}
