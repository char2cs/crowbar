package codec_test

import (
	"reflect"
	"testing"
	"unsafe"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/internal/codec"

	"github.com/char2cs/crowbar/extensions/git/tests/fake"

	hostfolderspec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	hostfolderstyle "github.com/char2cs/crowbar/extensions/git/internal/host/folder/style"

	domainfolder "github.com/char2cs/crowbar/extensions/git/tests/fake/folder"
)

func TestListDecodesEverySpecField(t *testing.T) {
	reader, _, _, host := fake.NewFolderPort(t.TempDir())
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

func TestDecodingFoldersReleasesEveryHostBufferOnce(t *testing.T) {
	freed := released{}
	folder := types.Folder{
		ID: handed("id"),
		Spec: types.FolderSpec{
			SpaceID:   handed("space"),
			Key:       types.FolderKey(handed("key")),
			Parent:    cm.Some(types.FolderKey(handed("parent"))),
			Path:      cm.Some(handed("path")),
			ForThread: cm.Some(handed("thread")),
			Style: types.Style{
				Icon:    handed("icon"),
				Label:   handed("label"),
				Subtext: cm.Some(handed("subtext")),
				View:    cm.Some(handed("view")),
			},
			State: types.FolderStateBusy(handed("detail")),
		},
	}
	decoded := codec.DecodeFolders(freed.release, cm.ToList([]types.Folder{folder}))
	if len(decoded) != 1 || decoded[0].Spec.State.Detail != "detail" {
		t.Fatalf("decoded = %+v", decoded)
	}
	freed.requireOnce(t, 12)
}

type released map[unsafe.Pointer]int

func (r released) release(held unsafe.Pointer) {
	r[held]++
}

func (r released) requireOnce(
	t *testing.T,
	want int,
) {
	t.Helper()
	if len(r) != want {
		t.Fatalf("released %d buffers, want %d", len(r), want)
	}
	for _, times := range r {
		if times != 1 {
			t.Fatalf("a buffer was released %d times", times)
		}
	}
}

func handed(text string) string {
	return string([]byte(text))
}
