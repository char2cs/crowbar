package host

import (
	"testing"

	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	style "github.com/char2cs/crowbar/extensions/git/internal/host/folder/style"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

const testSpace = "space-1"

func TestHostFoldersUpsertsListsAndRemoves(t *testing.T) {
	folders := Folders{Host: fake.NewHost(t.TempDir())}
	path, err := folders.AllocatePath(testSpace, "hint")
	if err != nil || path == "" {
		t.Fatalf("AllocatePath = %q, %v", path, err)
	}
	spec := spec.Spec{SpaceID: testSpace, Key: "k", Path: &path, Style: style.Style{Label: "l"}}
	if _, err = folders.Upsert(spec, nil); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	listed, err := folders.List(testSpace)
	if err != nil || len(listed) != 1 {
		t.Fatalf("List = %v, %v", listed, err)
	}
	if listed[0].Spec.Style.Label != "l" {
		t.Fatalf("label = %q", listed[0].Spec.Style.Label)
	}
	if err = folders.Remove(testSpace, "k"); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if listed, _ = folders.List(testSpace); len(listed) != 0 {
		t.Fatalf("after Remove = %v", listed)
	}
}
