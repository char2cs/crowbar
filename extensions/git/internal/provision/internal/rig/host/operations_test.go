package host_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/rig/host"
)

func TestOperationsStartRegistersTheOperationOnTheHost(t *testing.T) {
	world := fake.NewHost(t.TempDir())
	started, err := host.Operations{Host: world}.Start("provision", "Creating", nil, nil)
	if err != nil || started == nil {
		t.Fatalf("started = %v, err = %v", started, err)
	}
	if got := world.Operations.Started(); len(got) != 1 || got[0].Kind() != "provision" {
		t.Fatalf("started operations = %+v", got)
	}
}
