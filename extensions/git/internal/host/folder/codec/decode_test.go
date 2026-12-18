package codec_test

import (
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/internal/fixture/codecfix"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/style"
)

func TestListDecodesEverySpecField(t *testing.T) {
	port, host := rootfix.NewPort(t)
	seeded := fake.FolderSpec{
		SpaceID: "s1", Key: "wt:/b", Parent: codecfix.Text("repo:/a"), Path: codecfix.Text("/work/b"), ForThread: codecfix.Text("thread-1"),
		Style: fake.Style{Icon: "git", Font: "heading", Label: "b", Subtext: codecfix.Text("main"), TitleFrom: "thread", View: codecfix.Text("tree")},
		State: fake.FolderState{Phase: fake.PhaseFailed, Detail: "boom"},
	}
	_, err := host.Folders.Upsert(seeded, nil)
	rootfix.RequireNoError(t, err)
	_, err = host.Folders.Upsert(fake.FolderSpec{SpaceID: "s1", Key: "wt:/c", Style: fake.Style{Font: "mono", TitleFrom: "label"}, State: fake.FolderState{Phase: fake.PhaseBusy, Detail: "Creating"}}, nil)
	rootfix.RequireNoError(t, err)

	listed, err := port.List("s1")
	rootfix.RequireNoError(t, err)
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
	wantFirst := spec.Spec{
		SpaceID: "s1", Key: "wt:/b", Parent: codecfix.Text("repo:/a"), Path: codecfix.Text("/work/b"), ForThread: codecfix.Text("thread-1"),
		Style: style.Style{Icon: "git", Font: style.FontHeading, Label: "b", Subtext: codecfix.Text("main"), TitleFrom: style.TitleFromThread, View: codecfix.Text("tree")},
		State: spec.State{Phase: spec.PhaseFailed, Detail: "boom"},
	}
	wantSecond := spec.Spec{
		SpaceID: "s1", Key: "wt:/c",
		Style: style.Style{Font: style.FontMono, TitleFrom: style.TitleFromLabel},
		State: spec.State{Phase: spec.PhaseBusy, Detail: "Creating"},
	}
	if !reflect.DeepEqual(first.Spec, wantFirst) {
		t.Fatalf("first spec = %+v, want %+v", first.Spec, wantFirst)
	}
	if !reflect.DeepEqual(second.Spec, wantSecond) {
		t.Fatalf("second spec = %+v, want %+v", second.Spec, wantSecond)
	}
}
