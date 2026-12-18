package parse

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/ident"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/lex"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/model"
)

func TestParseFileDeclarations(t *testing.T) {
	src := `package ns:name@1.2.3;
@since(version = 0.2.0)
interface sample {
  use other.{first, second as renamed};
  use ns:remote/lib@0.1.0.{item};
  @unstable(feature = x)
  type alias = list<u8>;
  record point { x: s32, y: s32, }
  variant shape { dot, circle(f64), pair(tuple<u8, u8>) }
  enum color { red, green }
  flags perms { read, write }
  resource handle {
    constructor(seed: u32);
    size: func() -> u64;
    open: static func(path: string) -> result<handle, string>;
  }
  resource bare;
  %list: func(prefix: string) -> result<_, string>;
  run: func(cmd: borrow<handle>, items: option<list<string>>) -> result<option<u8>>;
}
world main {
  import sample;
  import ns:remote/lib@0.1.0;
  export sample;
}`
	pkg, err := File("f.wit", src)
	if err != nil {
		t.Fatalf("parseWitFile: %v", err)
	}
	if pkg.ID != (ident.PackageID{Namespace: "ns", Name: "name", Version: "1.2.3"}) {
		t.Fatalf("id = %+v", pkg.ID)
	}
	iface := pkg.Interfaces[0]
	if iface.ID != "ns:name/sample@1.2.3" || len(iface.Uses) != 3 {
		t.Fatalf("interface = %s uses=%d", iface.ID, len(iface.Uses))
	}
	remote := iface.Uses[2].Ref
	remoteMatches := remote.Namespace == "ns" && remote.Version == "0.1.0"
	if iface.Uses[1].Alias != "renamed" || !remoteMatches {
		t.Fatalf("uses = %+v", iface.Uses)
	}
	kinds := []model.Kind{model.KindAlias, model.KindRecord, model.KindVariant, model.KindEnum, model.KindFlags, model.KindResource, model.KindResource}
	for i, want := range kinds {
		if iface.Types[i].Kind != want {
			t.Fatalf("type %d kind = %v, want %v", i, iface.Types[i].Kind, want)
		}
	}
	methods := iface.Types[5].Methods
	wantKinds := []model.FuncKind{model.FuncConstructor, model.FuncMethod, model.FuncStatic}
	for i, want := range wantKinds {
		if methods[i].Kind != want || methods[i].Resource != iface.Types[5] {
			t.Fatalf("method %d = %+v", i, methods[i])
		}
	}
	if iface.Funcs[0].Name != "list" || iface.Funcs[0].Result.Ok != nil {
		t.Fatalf("escaped func = %+v", iface.Funcs[0])
	}
	world := pkg.Worlds[0]
	if len(world.ImportRefs) != 2 || len(world.ExportRefs) != 1 {
		t.Fatalf("world refs = %d/%d", len(world.ImportRefs), len(world.ExportRefs))
	}
}

type parseWitFileErrorsCase struct {
	name string
	src  string
}

func (tc parseWitFileErrorsCase) check(t *testing.T) {
	_, err := File("f.wit", tc.src)
	if !errors.Is(err, lex.ErrSyntax) {
		t.Fatalf("error = %v, want a syntax error", err)
	}
}

func TestParseFileErrors(t *testing.T) {
	cases := []parseWitFileErrorsCase{
		{name: "missing package", src: "interface i {}"},
		{name: "unknown declaration", src: "package a:b;\nrecord r {}"},
		{name: "unsupported item", src: "package a:b;\ninterface i { future f; }"},
		{name: "missing type", src: "package a:b;\ninterface i { record r { x: } }"},
		{name: "named results", src: "package a:b;\ninterface i { f: func() -> (a: u8); }"},
		{name: "unsupported world item", src: "package a:b;\nworld w { include x; }"},
		{name: "unterminated interface", src: "package a:b;\ninterface i {"},
		{name: "unterminated annotation", src: "package a:b;\n@since(version = 1\ninterface i {}"},
		{name: "missing version", src: "package a:b@;"},
		{name: "lexer failure", src: "package a:b; #"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
