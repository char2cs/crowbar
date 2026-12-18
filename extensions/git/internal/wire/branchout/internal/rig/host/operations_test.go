package host

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func TestHostOperationsStartsAndFinishesAnOperation(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	key := "k"
	operation, err := Operations{Host: host}.Start("kind", "label", &key, nil)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if err = operation.Succeed("done"); err != nil {
		t.Fatalf("Succeed: %v", err)
	}
	started := host.Operations.Started()
	if len(started) != 1 {
		t.Fatalf("started = %d", len(started))
	}
	outcome, finished := started[0].Result()
	if !finished || !outcome.Succeeded {
		t.Fatalf("outcome = %+v, finished = %v", outcome, finished)
	}
}
