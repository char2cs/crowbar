package folder_test

import (
	"reflect"
	"testing"

	fakefolder "github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder"
)

func text(value string) *string {
	return &value
}

type encodeCase struct {
	name string
	spec folder.Spec
	want fakefolder.FolderSpec
}

func TestUpsertEncodesEverySpecField(t *testing.T) {
	cases := []encodeCase{
		{
			name: "minimal",
			spec: repoSpec("s1", "repo:/a"),
			want: fakefolder.FolderSpec{SpaceID: "s1", Key: "repo:/a", Style: fakefolder.Style{Font: "text", Label: "repo:/a", TitleFrom: "label"}, State: fakefolder.FolderState{Phase: fakefolder.PhaseReady}},
		},
		{
			name: "heading thread titled busy child",
			spec: folder.Spec{
				SpaceID: "s1", Key: "wt:/b", Parent: text("repo:/a"), Path: text("/work/b"), ForThread: text("thread-1"),
				Style: folder.Style{Icon: "git", Font: folder.FontHeading, Label: "b", Subtext: text("main"), TitleFrom: folder.TitleFromThread, View: text("tree")},
				State: folder.State{Phase: folder.PhaseBusy, Detail: "Creating"},
			},
			want: fakefolder.FolderSpec{
				SpaceID: "s1", Key: "wt:/b", Parent: text("repo:/a"), Path: text("/work/b"), ForThread: text("thread-1"),
				Style: fakefolder.Style{Icon: "git", Font: "heading", Label: "b", Subtext: text("main"), TitleFrom: "thread", View: text("tree")},
				State: fakefolder.FolderState{Phase: fakefolder.PhaseBusy, Detail: "Creating"},
			},
		},
		{
			name: "mono failed",
			spec: folder.Spec{
				SpaceID: "s1", Key: "wt:/c",
				Style: folder.Style{Font: folder.FontMono, TitleFrom: folder.TitleFromLabel},
				State: folder.State{Phase: folder.PhaseFailed, Detail: "boom"},
			},
			want: fakefolder.FolderSpec{
				SpaceID: "s1", Key: "wt:/c",
				Style: fakefolder.Style{Font: "mono", TitleFrom: "label"},
				State: fakefolder.FolderState{Phase: fakefolder.PhaseFailed, Detail: "boom"},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func (c encodeCase) run(t *testing.T) {
	port, host := newPort(t)
	_, err := port.Upsert(c.spec, nil)
	requireNoError(t, err)
	stored, found := host.Folders.Find(c.spec.SpaceID, c.spec.Key)
	if !found {
		t.Fatal("folder not stored")
	}
	if !reflect.DeepEqual(stored.Spec, c.want) {
		t.Fatalf("stored %+v, want %+v", stored.Spec, c.want)
	}
}
