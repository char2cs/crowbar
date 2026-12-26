package play_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/fakerig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/playbook"
	"github.com/char2cs/crowbar/api/tests/flows/variant/ledger"
	"github.com/char2cs/crowbar/api/tests/flows/variant/play"
)

func TestThenFileChecks(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "README.md"), []byte("# hello\n"), 0o600))
	tests := []struct {
		name    string
		root    string
		check   invoke.FileCheck
		wantErr error
	}{
		{name: "content contained", root: root, check: invoke.FileCheck{Path: "README.md", Contains: "hello"}},
		{name: "any content when none asked", root: root, check: invoke.FileCheck{Path: "README.md"}},
		{name: "content missing", root: root, check: invoke.FileCheck{Path: "README.md", Contains: "bye"}, wantErr: ledger.ErrUnexpected},
		{name: "absent file is absent", root: root, check: invoke.FileCheck{Path: "absent.md", Absent: true}},
		{name: "absent file is there", root: root, check: invoke.FileCheck{Path: "README.md", Absent: true}, wantErr: ledger.ErrUnexpected},
		{name: "file missing", root: root, check: invoke.FileCheck{Path: "absent.md"}, wantErr: os.ErrNotExist},
		{name: "root missing", root: filepath.Join(root, "nope"), check: invoke.FileCheck{Path: "README.md"}, wantErr: os.ErrNotExist},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := fakerig.New()
			r.Root = tc.root
			job := playbook.Job(condition.VariantSteady, []script.Step{playbook.Post("a")}, []script.Check{{File: &tc.check}})
			err := play.NewActor(daemon.V1, r).Execute(context.Background(), job)
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestThenChecksRunInOrderAndNameTheFailingOne(t *testing.T) {
	r := fakerig.New()
	r.FailOn["read:second"] = client.ErrEventNotSeen
	then := []script.Check{
		{Stream: "first"},
		{WaitFor: &invoke.WaitFor{Event: "second", Deadline: time.Minute}},
		{Get: &invoke.Call{Action: "thread.get"}},
	}
	err := play.NewActor(daemon.V1, r).Execute(context.Background(), playbook.Job(condition.VariantSteady, []script.Step{playbook.Post("a")}, then))
	require.ErrorIs(t, err, client.ErrEventNotSeen)
	require.ErrorContains(t, err, "then check 2")
	require.NotContains(t, r.Ops(), "do:/thread.get")
}

func TestThenGetAndCLIChecks(t *testing.T) {
	r := fakerig.New()
	r.Body = `{"data":{"state":"idle"}}`
	then := []script.Check{
		{Get: &invoke.Call{Action: "thread.get", Expect: map[string]any{"state": "idle"}}},
		{CLI: &invoke.CLICall{Args: []string{"ext", "list"}}},
	}
	require.NoError(t, play.NewActor(daemon.V1, r).Execute(context.Background(), playbook.Job(condition.VariantSteady, []script.Step{playbook.Post("a")}, then)))
	require.Contains(t, r.Ops(), "cli:ext list")
}

func TestThenFileCheckStaysInsideTheRoot(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(filepath.Dir(root), "outside"), []byte("x"), 0o600))
	r := fakerig.New()
	r.Root = root
	job := playbook.Job(condition.VariantSteady, []script.Step{playbook.Post("a")}, []script.Check{{File: &invoke.FileCheck{Path: "../outside"}}})
	require.Error(t, play.NewActor(daemon.V1, r).Execute(context.Background(), job))
}
