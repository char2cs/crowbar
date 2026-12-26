package cutting_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout/cutting"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/record"
)

func TestSpecDescribesAReadyFolderForTheThread(t *testing.T) {
	spec := cutting.Cutting{Thread: "t1", Branch: "feat", Key: "k", Path: "/wt", Parent: "p"}.Spec()
	failed := spec.Key != "k" || *spec.Parent != "p" || *spec.Path != "/wt" || *spec.ForThread != "t1"
	if failed {
		t.Fatalf("spec = %+v", spec)
	}
	if spec.Style.Label != "feat" || spec.State.Phase != record.PhaseReady {
		t.Fatalf("style/state = %+v %+v", spec.Style, spec.State)
	}
}
