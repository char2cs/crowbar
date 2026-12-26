package resolve_test

import "testing"

func TestWitResolverUses(t *testing.T) {
	loaded := loadFixture(t, map[string]string{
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
	user, _ := loaded.Interface("a:b/user@1.0.0")
	base, _ := loaded.Interface("a:b/base@1.0.0")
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
