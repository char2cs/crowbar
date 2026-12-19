package resolve_test

import (
	"errors"
	"testing"

	contractpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/contract"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/fixture"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/load"
)

func TestResolverUses(t *testing.T) {
	contract := fixture.Load(t, map[string]string{
		"pkg/a.wit": `package a:b@1.0.0;
interface base { record item { id: u8 } }
interface user {
  use base.{item as thing};
  use c:d/lib@2.0.0.{tick};
  get: func(t: thing, at: tick) -> thing;
}`,
		"pkg/deps/lib/lib.wit": `package c:d@2.0.0;
interface lib { type tick = u64; }`,
	})
	user, _ := contract.Interface("a:b/user@1.0.0")
	base, _ := contract.Interface("a:b/base@1.0.0")
	get := user.Funcs[0]
	if get.Params[0].Type != base.Types[0] || get.Result != base.Types[0] {
		t.Fatal("aliased use must resolve to the original definition")
	}
	if user.Uses[0].From != base || user.Uses[1].From.ID != "c:d/lib@2.0.0" {
		t.Fatalf("use sources = %+v", user.Uses)
	}
	if get.Params[1].Type.Name != "tick" {
		t.Fatalf("cross-package use = %+v", get.Params[1].Type)
	}
}

type witResolverFailuresCase struct {
	name string
	wit  string
}

func (tc witResolverFailuresCase) check(t *testing.T) {
	_, err := load.Load(fixture.FS(map[string]string{"pkg/a.wit": tc.wit}), "pkg")
	if !errors.Is(err, contractpkg.ErrResolve) {
		t.Fatalf("error = %v, want a resolve error", err)
	}
}

func TestResolverFailures(t *testing.T) {
	cases := []witResolverFailuresCase{
		{name: "use of unknown interface", wit: "package a:b;\ninterface i { use nope.{t}; }"},
		{name: "use of unknown type", wit: "package a:b;\ninterface j { type t = u8; }\ninterface i { use j.{x}; }"},
		{name: "world import of unknown interface", wit: "package a:b;\nworld w { import nope; }"},
		{name: "world export of unknown interface", wit: "package a:b;\nworld w { export x:y/z@1.0.0; }"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
