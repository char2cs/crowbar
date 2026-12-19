package process_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/spawn"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/clock"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/process"
)

func startShell(
	t *testing.T,
	table *table,
	script string,
) spawn.Child {
	t.Helper()
	child, err := process.New(table.imports()).Run(spawn.Command{Template: "sh", Args: []string{"-c", script}, Cwd: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	return child
}

func TestChildReadsChunksThenWaits(t *testing.T) {
	table := newTable(fault.NewFaults())
	child := startShell(t, table, "printf out; printf err >&2; exit 2")
	want := []spawn.Chunk{{Data: []byte("out")}, {Stderr: true, Data: []byte("err")}}
	for _, chunk := range want {
		got, found, err := child.Read()
		if err != nil || !found {
			t.Fatalf("got %v %v, want a chunk", found, err)
		}
		if !reflect.DeepEqual(got, chunk) {
			t.Fatalf("got %+v, want %+v", got, chunk)
		}
	}
	if _, found, err := child.Read(); found || err != nil {
		t.Fatalf("expected end of output, got %v %v", found, err)
	}
	exit, err := child.Wait()
	if err != nil || exit != 2 {
		t.Fatalf("got %d, %v", exit, err)
	}
	if len(table.dropped) != 1 {
		t.Fatalf("dropped %d", len(table.dropped))
	}
}

func TestChildKillReleasesOnce(t *testing.T) {
	table := newTable(fault.NewFaults())
	child := startShell(t, table, "printf out")
	child.Kill()
	child.Kill()
	if !table.children[1].Killed() || len(table.dropped) != 1 {
		t.Fatalf("killed %v dropped %d", table.children[1].Killed(), len(table.dropped))
	}
	_, _, err := child.Read()
	requireKind(t, err, problem.KindFailed)
	_, err = child.Wait()
	requireKind(t, err, problem.KindFailed)
}

func TestRunnerKillsTheChildWhenReadTimesOut(t *testing.T) {
	table := newTable(fault.NewFaults())
	imports := table.imports()
	imports.Read = func(uint32) (result readResult) {
		result.SetErr(types.ErrorTimeout())
		return result
	}
	runner := cli.New(process.New(imports), clock.New(time.Time{}), nil)
	_, err := runner.Run(cli.Request{Template: "sh", Args: []string{"-c", "printf out"}, Cwd: t.TempDir()})
	var failure problem.Error
	if !errors.As(err, &failure) || failure.Kind != problem.KindTimeout {
		t.Fatalf("got %v", err)
	}
	if !table.children[1].Killed() || len(table.dropped) != 1 {
		t.Fatalf("killed %v dropped %d", table.children[1].Killed(), len(table.dropped))
	}
}

func TestChildWaitFailureIsMapped(t *testing.T) {
	table := newTable(fault.NewFaults())
	imports := table.imports()
	imports.Wait = func(uint32) (result waitResult) {
		result.SetErr(types.ErrorCancelled())
		return result
	}
	child, err := process.New(imports).Run(spawn.Command{Template: "sh", Args: []string{"-c", "exit 0"}, Cwd: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	_, err = child.Wait()
	requireKind(t, err, problem.KindCancelled)
	if len(table.dropped) != 1 {
		t.Fatalf("dropped %d", len(table.dropped))
	}
}
