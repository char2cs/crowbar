package variant_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestThenFileChecks(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "README.md"), []byte("# hello\n"), 0o600))
	tests := []struct {
		name    string
		root    string
		check   scenario.FileCheck
		wantErr error
	}{
		{name: "content contained", root: root, check: scenario.FileCheck{Path: "README.md", Contains: "hello"}},
		{name: "any content when none asked", root: root, check: scenario.FileCheck{Path: "README.md"}},
		{name: "content missing", root: root, check: scenario.FileCheck{Path: "README.md", Contains: "bye"}, wantErr: variant.ErrUnexpected},
		{name: "file missing", root: root, check: scenario.FileCheck{Path: "absent.md"}, wantErr: os.ErrNotExist},
		{name: "root missing", root: filepath.Join(root, "nope"), check: scenario.FileCheck{Path: "README.md"}, wantErr: os.ErrNotExist},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.root = tc.root
			job := jobOf(scenario.VariantSteady, []scenario.Step{post("a")}, []scenario.Check{{File: &tc.check}})
			err := variant.NewPlayer(daemon.V1, r).Execute(context.Background(), job)
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestThenChecksRunInOrderAndNameTheFailingOne(t *testing.T) {
	r := newRig()
	r.failOn["read:second"] = client.ErrEventNotSeen
	then := []scenario.Check{
		{Stream: "first"},
		{Stream: "second"},
		{Get: &scenario.Call{Action: "thread.get"}},
	}
	err := variant.NewPlayer(daemon.V1, r).Execute(context.Background(), jobOf(scenario.VariantSteady, []scenario.Step{post("a")}, then))
	require.ErrorIs(t, err, client.ErrEventNotSeen)
	require.ErrorContains(t, err, "then check 2")
	require.NotContains(t, r.ops(), "do:/thread.get")
}

func TestThenGetAndCLIChecks(t *testing.T) {
	r := newRig()
	r.body = `{"data":{"state":"idle"}}`
	then := []scenario.Check{
		{Get: &scenario.Call{Action: "thread.get", Expect: map[string]any{"state": "idle"}}},
		{CLI: &scenario.CLICall{Args: []string{"ext", "list"}}},
	}
	require.NoError(t, variant.NewPlayer(daemon.V1, r).Execute(context.Background(), jobOf(scenario.VariantSteady, []scenario.Step{post("a")}, then)))
	require.Contains(t, r.ops(), "cli:ext list")
}

func TestThenFileCheckStaysInsideTheRoot(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(filepath.Dir(root), "outside"), []byte("x"), 0o600))
	r := newRig()
	r.root = root
	job := jobOf(scenario.VariantSteady, []scenario.Step{post("a")}, []scenario.Check{{File: &scenario.FileCheck{Path: "../outside"}}})
	require.Error(t, variant.NewPlayer(daemon.V1, r).Execute(context.Background(), job))
}
