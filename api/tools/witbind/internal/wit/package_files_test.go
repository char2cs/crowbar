package wit

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/fault"
)

func (tc loadWitOrdersDependenciesFirstCase) check(t *testing.T) {
	loaded := loadFixture(t, map[string]string{"pkg/types.wit": tc.wit})
	iface, found := loaded.Interface("a:b/types@1.0.0")
	if !found {
		t.Fatal("interface types not found")
	}
	if got := typeNames(iface.Types); !slices.Equal(got, tc.want) {
		t.Fatalf("types = %v, want %v", got, tc.want)
	}
}

func TestLoadWitMergesFilesAndDeps(t *testing.T) {
	loaded := loadFixture(t, map[string]string{
		"pkg/a.wit": `package a:b@1.0.0;
interface one { use dep:lib/clock@0.2.0.{instant}; now: func() -> instant; }`,
		"pkg/b.wit": `package a:b@1.0.0;
world main { import one; import dep:lib/clock@0.2.0; export two; }
interface two { ping: func(); }`,
		"pkg/deps/clock/clock.wit": `package dep:lib@0.2.0;
interface clock { type instant = u64; }`,
		"pkg/notes.txt": "ignored",
	})
	world, found := loaded.World("a:b/main@1.0.0")
	if !found {
		t.Fatal("world not found")
	}
	if len(world.Imports) != 2 || len(world.Exports) != 1 {
		t.Fatalf("imports=%d exports=%d", len(world.Imports), len(world.Exports))
	}
	var ids []string
	for _, pkg := range loaded.Packages {
		ids = append(ids, pkg.ID.String())
	}
	if want := []string{"dep:lib@0.2.0", "a:b@1.0.0"}; !slices.Equal(ids, want) {
		t.Fatalf("package order = %v, want %v", ids, want)
	}
	first := loaded.Interfaces[0].ID
	if first != "dep:lib/clock@0.2.0" {
		t.Fatalf("first interface = %q", first)
	}
}

type loadWitErrorsCase struct {
	name  string
	files map[string]string
	is    error
}

func (tc loadWitErrorsCase) check(t *testing.T) {
	_, err := Load(fixtureFS(tc.files), "pkg")
	if err == nil {
		t.Fatal("expected an error")
	}
	if tc.is != nil && !errors.Is(err, tc.is) {
		t.Fatalf("error %v does not match %v", err, tc.is)
	}
}

func TestLoadWitErrors(t *testing.T) {
	cases := []loadWitErrorsCase{
		{
			name:  "no wit files",
			files: map[string]string{"pkg/readme.txt": "x"},
		},
		{
			name:  "syntax error",
			files: map[string]string{"pkg/a.wit": "package a:b;\ninterface i { record r { x: } }"},
			is:    fault.ErrSyntax,
		},
		{
			name:  "unknown type",
			files: map[string]string{"pkg/a.wit": "package a:b;\ninterface i { record r { x: missing } }"},
			is:    fault.ErrResolve,
		},
		{
			name: "packages disagree",
			files: map[string]string{
				"pkg/a.wit": "package a:b;\ninterface i {}",
				"pkg/b.wit": "package a:c;\ninterface j {}",
			},
			is: fault.ErrResolve,
		},
		{
			name: "duplicate interface",
			files: map[string]string{
				"pkg/a.wit": "package a:b;\ninterface i {}",
				"pkg/b.wit": "package a:b;\ninterface i {}",
			},
			is: fault.ErrResolve,
		},
		{
			name: "interface cycle",
			files: map[string]string{
				"pkg/a.wit": "package a:b;\ninterface x { use y.{t}; type s = u8; }\ninterface y { use x.{s}; type t = u8; }",
			},
			is: fault.ErrResolve,
		},
		{
			name: "package cycle",
			files: map[string]string{
				"pkg/a.wit":           "package a:b@1.0.0;\ninterface x { use c:d/y@1.0.0.{t}; type s = u8; }",
				"pkg/deps/d/d.wit":    "package c:d@1.0.0;\ninterface y { type t = u8; }\nworld w { import a:b/x@1.0.0; }",
				"pkg/deps/d/more.wit": "package c:d@1.0.0;\ninterface z { use a:b/x@1.0.0.{s}; }",
			},
			is: fault.ErrResolve,
		},
		{
			name: "type cycle",
			files: map[string]string{
				"pkg/a.wit": "package a:b;\ninterface i { type x = y; type y = x; }",
			},
			is: fault.ErrResolve,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
