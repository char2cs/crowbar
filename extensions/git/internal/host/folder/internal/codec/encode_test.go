package codec_test

import (
	"reflect"
	"testing"

	domainfolder "github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	folderfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/internal/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/internal/style"
)

type encodeCase struct {
	name string
	spec spec.Spec
	want domainfolder.FolderSpec
}

func TestUpsertEncodesEverySpecField(t *testing.T) {
	cases := []encodeCase{
		{
			name: "minimal",
			spec: repoSpec("s1", "repo:/a"),
			want: domainfolder.FolderSpec{SpaceID: "s1", Key: "repo:/a", Style: domainfolder.Style{Font: "text", Label: "repo:/a", TitleFrom: "label"}, State: domainfolder.FolderState{Phase: domainfolder.PhaseReady}},
		},
		{
			name: "heading thread titled busy child",
			spec: spec.Spec{
				SpaceID: "s1", Key: "wt:/b", Parent: text("repo:/a"), Path: text("/work/b"), ForThread: text("thread-1"),
				Style: style.Style{Icon: "git", Font: style.FontHeading, Label: "b", Subtext: text("main"), TitleFrom: style.TitleFromThread, View: text("tree")},
				State: spec.State{Phase: spec.PhaseBusy, Detail: "Creating"},
			},
			want: domainfolder.FolderSpec{
				SpaceID: "s1", Key: "wt:/b", Parent: text("repo:/a"), Path: text("/work/b"), ForThread: text("thread-1"),
				Style: domainfolder.Style{Icon: "git", Font: "heading", Label: "b", Subtext: text("main"), TitleFrom: "thread", View: text("tree")},
				State: domainfolder.FolderState{Phase: domainfolder.PhaseBusy, Detail: "Creating"},
			},
		},
		{
			name: "mono failed",
			spec: spec.Spec{
				SpaceID: "s1", Key: "wt:/c",
				Style: style.Style{Font: style.FontMono, TitleFrom: style.TitleFromLabel},
				State: spec.State{Phase: spec.PhaseFailed, Detail: "boom"},
			},
			want: domainfolder.FolderSpec{
				SpaceID: "s1", Key: "wt:/c",
				Style: domainfolder.Style{Font: "mono", TitleFrom: "label"},
				State: domainfolder.FolderState{Phase: domainfolder.PhaseFailed, Detail: "boom"},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func (c encodeCase) run(t *testing.T) {
	_, writer, _, host := folderfake.NewPort(t.TempDir())
	_, err := writer.Upsert(c.spec, nil)
	requireNoError(t, err)
	stored, found := host.Folders.Find(c.spec.SpaceID, c.spec.Key)
	if !found {
		t.Fatal("folder not stored")
	}
	if !reflect.DeepEqual(stored.Spec, c.want) {
		t.Fatalf("stored %+v, want %+v", stored.Spec, c.want)
	}
}
