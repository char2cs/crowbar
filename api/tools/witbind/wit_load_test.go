package witbind

import (
	"errors"
	"os"
	"testing"
	"testing/fstest"
)

const realContractDir = "../../wit/crowbar-extension@1"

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
) *WitContract {
	t.Helper()
	contract, err := LoadWit(fixtureFS(files), "pkg")
	if err != nil {
		t.Fatalf("LoadWit: %v", err)
	}
	return contract
}

func typeNames(types []*WitType) (names []string) {
	for _, current := range types {
		names = append(names, current.Name)
	}
	return names
}

func equalStrings(
	left []string,
	right []string,
) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}

type loadWitOrdersDependenciesFirstCase struct {
	name string
	wit  string
	want []string
}

func (tc loadWitOrdersDependenciesFirstCase) check(t *testing.T) {
	contract := loadFixture(t, map[string]string{"pkg/types.wit": tc.wit})
	iface, found := contract.Interface("a:b/types@1.0.0")
	if !found {
		t.Fatal("interface types not found")
	}
	if got := typeNames(iface.Types); !equalStrings(got, tc.want) {
		t.Fatalf("types = %v, want %v", got, tc.want)
	}
}

func TestLoadWitOrdersDependenciesFirst(t *testing.T) {
	cases := []loadWitOrdersDependenciesFirstCase{
		{
			name: "record after the variant it uses",
			wit: `package a:b@1.0.0;
interface types {
  record context { origin: origin }
  variant origin { user, agent(string) }
}`,
			want: []string{"origin", "context"},
		},
		{
			name: "chain declared in reverse",
			wit: `package a:b@1.0.0;
interface types {
  record outer { inner: list<middle> }
  record middle { leaf: option<leaf> }
  record leaf { value: u8 }
}`,
			want: []string{"leaf", "middle", "outer"},
		},
		{
			name: "alias target first",
			wit: `package a:b@1.0.0;
interface types {
  type handle = tag;
  enum tag { one, two }
}`,
			want: []string{"tag", "handle"},
		},
		{
			name: "resource before the record owning it",
			wit: `package a:b@1.0.0;
interface types {
  record holder { child: own<child> }
  resource child { read: func() -> u8; }
}`,
			want: []string{"child", "holder"},
		},
		{
			name: "independent types keep source order",
			wit: `package a:b@1.0.0;
interface types {
  record first { a: u8 }
  record second { b: u8 }
}`,
			want: []string{"first", "second"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

func TestLoadWitMergesFilesAndDeps(t *testing.T) {
	contract := loadFixture(t, map[string]string{
		"pkg/a.wit": `package a:b@1.0.0;
interface one { use dep:lib/clock@0.2.0.{instant}; now: func() -> instant; }`,
		"pkg/b.wit": `package a:b@1.0.0;
world main { import one; import dep:lib/clock@0.2.0; export two; }
interface two { ping: func(); }`,
		"pkg/deps/clock/clock.wit": `package dep:lib@0.2.0;
interface clock { type instant = u64; }`,
		"pkg/notes.txt": "ignored",
	})
	world, found := contract.World("a:b/main@1.0.0")
	if !found {
		t.Fatal("world not found")
	}
	if len(world.Imports) != 2 || len(world.Exports) != 1 {
		t.Fatalf("imports=%d exports=%d", len(world.Imports), len(world.Exports))
	}
	var ids []string
	for _, pkg := range contract.Packages {
		ids = append(ids, pkg.ID.String())
	}
	if want := []string{"dep:lib@0.2.0", "a:b@1.0.0"}; !equalStrings(ids, want) {
		t.Fatalf("package order = %v, want %v", ids, want)
	}
	first := contract.Interfaces[0].ID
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
	_, err := LoadWit(fixtureFS(tc.files), "pkg")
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
			is:    ErrWitSyntax,
		},
		{
			name:  "unknown type",
			files: map[string]string{"pkg/a.wit": "package a:b;\ninterface i { record r { x: missing } }"},
			is:    ErrWitResolve,
		},
		{
			name: "packages disagree",
			files: map[string]string{
				"pkg/a.wit": "package a:b;\ninterface i {}",
				"pkg/b.wit": "package a:c;\ninterface j {}",
			},
			is: ErrWitResolve,
		},
		{
			name: "duplicate interface",
			files: map[string]string{
				"pkg/a.wit": "package a:b;\ninterface i {}",
				"pkg/b.wit": "package a:b;\ninterface i {}",
			},
			is: ErrWitResolve,
		},
		{
			name: "interface cycle",
			files: map[string]string{
				"pkg/a.wit": "package a:b;\ninterface x { use y.{t}; type s = u8; }\ninterface y { use x.{s}; type t = u8; }",
			},
			is: ErrWitResolve,
		},
		{
			name: "package cycle",
			files: map[string]string{
				"pkg/a.wit":           "package a:b@1.0.0;\ninterface x { use c:d/y@1.0.0.{t}; type s = u8; }",
				"pkg/deps/d/d.wit":    "package c:d@1.0.0;\ninterface y { type t = u8; }\nworld w { import a:b/x@1.0.0; }",
				"pkg/deps/d/more.wit": "package c:d@1.0.0;\ninterface z { use a:b/x@1.0.0.{s}; }",
			},
			is: ErrWitResolve,
		},
		{
			name: "type cycle",
			files: map[string]string{
				"pkg/a.wit": "package a:b;\ninterface i { type x = y; type y = x; }",
			},
			is: ErrWitResolve,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

func TestLoadWitRealContract(t *testing.T) {
	contract, err := LoadWit(os.DirFS(realContractDir), ".")
	if err != nil {
		t.Fatalf("LoadWit: %v", err)
	}
	world, found := contract.World("crowbar:extension/extension@1.0.0")
	if !found {
		t.Fatal("versioned world id not resolved")
	}
	if len(world.Imports) != 19 || len(world.Exports) != 1 {
		t.Fatalf("imports=%d exports=%d", len(world.Imports), len(world.Exports))
	}
	if _, found = contract.Interface("wasi:clocks/wall-clock@0.2.0"); !found {
		t.Fatal("versioned import wasi:clocks/wall-clock@0.2.0 not found")
	}
	types, found := contract.Interface("crowbar:extension/types@1.0.0")
	if !found {
		t.Fatal("types interface not found")
	}
	assertBefore(t, typeNames(types.Types), "origin", "context")
	assertBefore(t, typeNames(types.Types), "field-kind", "field")
	assertBefore(t, typeNames(types.Types), "options-source", "field-kind")
}

func assertBefore(
	t *testing.T,
	names []string,
	first string,
	second string,
) {
	t.Helper()
	position := map[string]int{}
	for i, name := range names {
		position[name] = i
	}
	if _, ok := position[first]; !ok {
		t.Fatalf("%s missing", first)
	}
	if position[first] >= position[second] {
		t.Fatalf("%s must be declared before %s", first, second)
	}
}
