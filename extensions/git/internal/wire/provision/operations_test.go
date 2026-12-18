package provision_test

import (
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/provision"
)

func TestOperationsStartCarriesTheScope(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	operations := wire.NewDeps(wire.Ports{Operations: operationPort(host)}).Operations
	key := "repo:/work/app/wt:/work/wt"
	thread := "t1"
	if _, err := operations.Start("git.worktree-add", "Creating", &key, &thread); err != nil {
		t.Fatalf("start: %v", err)
	}
	started := host.Operations.Started()[0]
	got := []any{started.Kind(), started.Label(), *started.Folder(), *started.Thread()}
	want := []any{"git.worktree-add", "Creating", key, thread}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("started = %v, want %v", got, want)
	}
}

func TestOperationsStartFailureIsReturned(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	host.Faults.Inject(fault.CallOperationsStart, fault.NewError(fault.KindUnavailable, "down"), 1)
	operations := wire.NewDeps(wire.Ports{Operations: operationPort(host)}).Operations
	if _, err := operations.Start("k", "l", nil, nil); err == nil {
		t.Fatal("want an error")
	}
}
