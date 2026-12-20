package codec_test

import (
	"reflect"
	"testing"

	hostfolderspec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	hostfolderstyle "github.com/char2cs/crowbar/extensions/git/internal/host/folder/style"

	domainfolder "github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	folderfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/folder"
)

func TestListDecodesEverySpecField(t *testing.T) {
	reader, _, _, host := folderfake.NewPort(t.TempDir())
	seeded := domainfolder.Spec{
		SpaceID: "s1", Key: "wt:/b", Parent: text("repo:/a"), Path: text("/work/b"), ForThread: text("thread-1"),
		Style: domainfolder.Style{Icon: "git", Font: "heading", Label: "b", Subtext: text("main"), TitleFrom: "thread", View: text("tree")},
		State: domainfolder.State{Phase: domainfolder.PhaseFailed, Detail: "boom"},
	}
	_, err := host.Folders.Upsert(seeded, nil)
	requireNoError(t, err)
	_, err = host.Folders.Upsert(domainfolder.Spec{SpaceID: "s1", Key: "wt:/c", Style: domainfolder.Style{Font: "mono", TitleFrom: "label"}, State: domainfolder.State{Phase: domainfolder.PhaseBusy, Detail: "Creating"}}, nil)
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
	wantFirst := hostfolderspec.Spec{
		SpaceID: "s1", Key: "wt:/b", Parent: text("repo:/a"), Path: text("/work/b"), ForThread: text("thread-1"),
		Style: hostfolderstyle.Style{Icon: "git", Font: hostfolderstyle.FontHeading, Label: "b", Subtext: text("main"), TitleFrom: hostfolderstyle.TitleFromThread, View: text("tree")},
		State: hostfolderspec.State{Phase: hostfolderspec.PhaseFailed, Detail: "boom"},
	}
	wantSecond := hostfolderspec.Spec{
		SpaceID: "s1", Key: "wt:/c",
		Style: hostfolderstyle.Style{Font: hostfolderstyle.FontMono, TitleFrom: hostfolderstyle.TitleFromLabel},
		State: hostfolderspec.State{Phase: hostfolderspec.PhaseBusy, Detail: "Creating"},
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
) hostfolderspec.Spec {
	return hostfolderspec.Spec{
		SpaceID: space,
		Key:     key,
		Style:   hostfolderstyle.Style{Font: hostfolderstyle.FontText, Label: key, TitleFrom: hostfolderstyle.TitleFromLabel},
		State:   hostfolderspec.State{Phase: hostfolderspec.PhaseReady},
	}
}
