package wit

import (
	"os"
	"testing"
	"testing/fstest"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/contract"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

type loadWitOrdersDependenciesFirstCase struct {
	name string
	wit  string
	want []string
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

func TestLoadWitRealContract(t *testing.T) {
	loaded, err := Load(os.DirFS(realContractDir), ".")
	if err != nil {
		t.Fatalf("LoadWit: %v", err)
	}
	world, found := loaded.World("crowbar:extension/extension@1.0.0")
	if !found {
		t.Fatal("versioned world id not resolved")
	}
	if len(world.Imports) != 19 || len(world.Exports) != 1 {
		t.Fatalf("imports=%d exports=%d", len(world.Imports), len(world.Exports))
	}
	if _, found = loaded.Interface("wasi:clocks/wall-clock@0.2.0"); !found {
		t.Fatal("versioned import wasi:clocks/wall-clock@0.2.0 not found")
	}
	types, found := loaded.Interface("crowbar:extension/types@1.0.0")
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
	loaded, err := Load(fixtureFS(files), "pkg")
	if err != nil {
		t.Fatalf("LoadWit: %v", err)
	}
	return loaded
}

func typeNames(types []*model.Type) (names []string) {
	for _, current := range types {
		names = append(names, current.Name)
	}
	return names
}

const realContractDir = "../../../../wit/crowbar-extension@1"
