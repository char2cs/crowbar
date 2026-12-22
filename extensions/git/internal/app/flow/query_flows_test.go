package flow_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app/double/world"
	"github.com/char2cs/crowbar/extensions/git/internal/app/flow"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

type newQueryFlowsSharesTheSessionCase struct {
	name  string
	bound bool
}

func (tc newQueryFlowsSharesTheSessionCase) run(t *testing.T) {
	if !tc.bound {
		t.Fatalf("%s is not wired", tc.name)
	}
}

func TestNewQueryFlowsSharesTheSession(t *testing.T) {
	s := newStack(t)
	s.world.SeedRepo(t)
	key, _ := s.world.SeedWorktree(t, "feat")
	head := strings.TrimSpace(s.world.Repo.Git("rev-parse", "HEAD"))
	state := s.state()
	queries := flow.NewQueryFlows(
		s.ports,
		s.core,
		state,
		s.calls,
		flow.NewWorktreeFlows(s.ports, s.core, state),
		flow.NewRecordFlows(s.ports, s.core, state),
	)
	base, err := queries.Refs.Base(invocation.Call{FolderKey: key, CWD: world.WorktreePath(key)})
	if err != nil {
		t.Fatal(err)
	}
	tests := []newQueryFlowsSharesTheSessionCase{
		{name: "change", bound: queries.Change != nil},
		{name: "tool", bound: queries.Tool != nil},
		{name: "identities", bound: queries.Identities != nil},
		{name: "refs session", bound: base == head},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
