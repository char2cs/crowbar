package rig

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func TestHostOperationsStartsAndFinishesAnOperation(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	key := "k"
	operation, err := hostOperations{host: host}.Start("kind", "label", &key, nil)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if err = operation.Succeed("done"); err != nil {
		t.Fatalf("Succeed: %v", err)
	}
	started := host.Operations.Started()
	RequireEqual(t, len(started), 1)
	outcome, finished := started[0].Result()
	RequireEqual(t, finished && outcome.Succeeded, true)
}
