package resolve_test

import (
	"errors"
	"testing"
	"testing/fstest"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/contract"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/fault"
)

type witResolverFailuresCase struct {
	name string
	wit  string
}

func (tc witResolverFailuresCase) check(t *testing.T) {
	_, err := wit.Load(fixtureFS(map[string]string{"pkg/a.wit": tc.wit}), "pkg")
	if !errors.Is(err, fault.ErrResolve) {
		t.Fatalf("error = %v, want a resolve error", err)
	}
}

func TestWitResolverFailures(t *testing.T) {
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

func fixtureFS(files map[string]string) (fsys fstest.MapFS) {
	fsys = fstest.MapFS{}
	for name, content := range files {
		fsys[name] = &fstest.MapFile{Data: []byte(content)}
	}
	return fsys
}

func loadFixture(
	t *testing.T,
	files map[string]string,
) *contract.Contract {
	t.Helper()
	loaded, err := wit.Load(fixtureFS(files), "pkg")
	if err != nil {
		t.Fatalf("LoadWit: %v", err)
	}
	return loaded
}
