package folder_test

import (
	"reflect"
	"testing"

	fakefolder "github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder"
)

func TestListDecodesEverySpecField(t *testing.T) {
	port, host := newPort(t)
	seeded := fakefolder.FolderSpec{
		SpaceID: "s1", Key: "wt:/b", Parent: text("repo:/a"), Path: text("/work/b"), ForThread: text("thread-1"),
		Style: fakefolder.Style{Icon: "git", Font: "heading", Label: "b", Subtext: text("main"), TitleFrom: "thread", View: text("tree")},
		State: fakefolder.FolderState{Phase: fakefolder.PhaseFailed, Detail: "boom"},
	}
	_, err := host.Folders.Upsert(seeded, nil)
	requireNoError(t, err)
	_, err = host.Folders.Upsert(fakefolder.FolderSpec{SpaceID: "s1", Key: "wt:/c", Style: fakefolder.Style{Font: "mono", TitleFrom: "label"}, State: fakefolder.FolderState{Phase: fakefolder.PhaseBusy, Detail: "Creating"}}, nil)
	requireNoError(t, err)

	listed, err := port.List("s1")
	requireNoError(t, err)
	if len(listed) != 2 {
		t.Fatalf("listed = %+v", listed)
	}
	first, second := listed[0], listed[1]
	if first.Rev != 1 || first.ID == "" {
		t.Fatalf("first = %+v", first)
	}
	if first.Detached {
		t.Fatalf("first = %+v", first)
	}
	wantFirst := folder.Spec{
		SpaceID: "s1", Key: "wt:/b", Parent: text("repo:/a"), Path: text("/work/b"), ForThread: text("thread-1"),
		Style: folder.Style{Icon: "git", Font: folder.FontHeading, Label: "b", Subtext: text("main"), TitleFrom: folder.TitleFromThread, View: text("tree")},
		State: folder.State{Phase: folder.PhaseFailed, Detail: "boom"},
	}
	wantSecond := folder.Spec{
		SpaceID: "s1", Key: "wt:/c",
		Style: folder.Style{Font: folder.FontMono, TitleFrom: folder.TitleFromLabel},
		State: folder.State{Phase: folder.PhaseBusy, Detail: "Creating"},
	}
	if !reflect.DeepEqual(first.Spec, wantFirst) {
		t.Fatalf("first spec = %+v, want %+v", first.Spec, wantFirst)
	}
	if !reflect.DeepEqual(second.Spec, wantSecond) {
		t.Fatalf("second spec = %+v, want %+v", second.Spec, wantSecond)
	}
}
