package codec_test

import (
	"reflect"
	"testing"

	domainfolder "github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	folderfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/internal/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/internal/style"
)

func TestListDecodesEverySpecField(t *testing.T) {
	reader, _, _, host := folderfake.NewPort(t.TempDir())
	seeded := domainfolder.FolderSpec{
		SpaceID: "s1", Key: "wt:/b", Parent: text("repo:/a"), Path: text("/work/b"), ForThread: text("thread-1"),
		Style: domainfolder.Style{Icon: "git", Font: "heading", Label: "b", Subtext: text("main"), TitleFrom: "thread", View: text("tree")},
		State: domainfolder.FolderState{Phase: domainfolder.PhaseFailed, Detail: "boom"},
	}
	_, err := host.Folders.Upsert(seeded, nil)
	requireNoError(t, err)
	_, err = host.Folders.Upsert(domainfolder.FolderSpec{SpaceID: "s1", Key: "wt:/c", Style: domainfolder.Style{Font: "mono", TitleFrom: "label"}, State: domainfolder.FolderState{Phase: domainfolder.PhaseBusy, Detail: "Creating"}}, nil)
	requireNoError(t, err)

	listed, err := reader.List("s1")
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
	wantFirst := spec.Spec{
		SpaceID: "s1", Key: "wt:/b", Parent: text("repo:/a"), Path: text("/work/b"), ForThread: text("thread-1"),
		Style: style.Style{Icon: "git", Font: style.FontHeading, Label: "b", Subtext: text("main"), TitleFrom: style.TitleFromThread, View: text("tree")},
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

func requireNoError(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func text(value string) *string {
	return &value
}

func repoSpec(
	space string,
	key string,
) folder.Spec {
	return folder.Spec{
		SpaceID: space,
		Key:     key,
		Style:   folder.Style{Font: folder.FontText, Label: key, TitleFrom: folder.TitleFromLabel},
		State:   folder.State{Phase: folder.PhaseReady},
	}
}
