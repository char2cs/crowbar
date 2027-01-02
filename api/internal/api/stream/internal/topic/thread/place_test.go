package thread_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/thread"
	"github.com/char2cs/crowbar/api/internal/app/model/folderview"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
)

func TestPlace_TheThreadStaysUnderItsParentUnlessItWasPutSomewhere(t *testing.T) {
	view := folderview.ThreadView{Thread: "t1", ParentThread: "t0"}
	tests := []struct {
		name string
		to   *folder.Drop
		want *thread.Place
	}{
		{"it is not to move", nil, nil},
		{"it was put in a folder", &folder.Drop{At: folder.Placement{Folder: "f2", Order: 3}, Following: []string{"t4"}}, &thread.Place{Folder: "f2", Order: 3, Following: []string{"t4"}}},
		{"it was asked with a sort number", &folder.Drop{At: folder.Placement{Folder: "f2", Order: -5}}, &thread.Place{Folder: "f2"}},
		{"it is only to work elsewhere", &folder.Drop{At: folder.Placement{Folder: "f2", Order: folder.NoPosition}}, &thread.Place{Folder: "f2", ParentThread: "t0"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, thread.Of(view, threadview.Info{MovingTo: tt.to}).MovingTo)
		})
	}
}
