package flow_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app/flow"
	"github.com/char2cs/crowbar/extensions/git/internal/checkout"
	"github.com/char2cs/crowbar/extensions/git/internal/checkout/record"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"
	"github.com/char2cs/crowbar/extensions/git/tests/world"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
	"github.com/char2cs/crowbar/extensions/guest/slot"
)

func TestNewServeFlowsServesBothInterfaces(t *testing.T) {
	s := newStack(t)
	flows := flow.NewServeFlows(s.ports, s.core)
	for name, served := range map[string]int{"hosting": len(flows.Hosting.Serves()), "checkouts": len(flows.Checkouts.Serves())} {
		if served == 0 {
			t.Fatalf("%s serves nothing", name)
		}
	}
}

func hostileHook(
	t *testing.T,
	w *world.World,
) (
	marker string,
) {
	t.Helper()
	marker = filepath.Join(t.TempDir(), "ran")
	hook := filepath.Join(w.Repo.Dir(), ".git", "hooks", "post-checkout")
	expect.Equal(t, os.WriteFile(hook, []byte("#!/bin/sh\necho ran >> "+marker+"\n"), 0o700), nil)
	return marker
}

func TestANewBranchIsAnOrdinaryBranchRowAndRunsNoHook(t *testing.T) {
	s := newStack(t)
	s.ports = s.ports.Observe(s.state().Rows)
	w := s.world
	w.SeedRepo(t)
	w.Repo.Git("remote", "add", "origin", "git@github.com:acme/api.git")
	w.Repo.Git("config", "core.sshCommand", "false")
	marker := hostileHook(t, w)
	serves := flow.NewServeFlows(s.ports, s.core).Checkouts.Serves()
	handler := serves[slot.ServeKey{Interface: checkout.Interface, Function: "new-branch"}]
	result, err := handler(invocation.Call{SpaceID: world.Space}, `{"repository":"acme/api","branch":"topic"}`)
	expect.Equal(t, err, nil)
	made := record.Checkout{}
	expect.Equal(t, json.Unmarshal([]byte(result), &made), nil)
	row, found := w.Host.Folders.Find(world.Space, w.RepoKey()+"/wt:"+made.Path)
	expect.Equal(t, found, true)
	expect.Equal(t, row.Spec.Style.Label, "topic")
	_, err = os.Stat(marker)
	expect.Equal(t, os.IsNotExist(err), true)
}
