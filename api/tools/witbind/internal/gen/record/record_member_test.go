package record

import (
	"slices"
	"testing"
	"testing/fstest"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/contract"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/layout"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/typing"
)

type genMemberCase struct {
	name    string
	expr    string
	goNames []string
	offsets []int
}

func (tc genMemberCase) check(t *testing.T) {
	defs := "record rec { a: u8, b: string, c: u64 }"
	members := genMembersOf(layout.New(), typing.Resolve(typeOf(t, defs, tc.expr)))
	var names []string
	var offsets []int
	for _, member := range members {
		names = append(names, member.Go)
		offsets = append(offsets, member.Offset)
	}
	if !slices.Equal(names, tc.goNames) || !slices.Equal(offsets, tc.offsets) {
		t.Fatalf("names = %v, offsets = %v", names, offsets)
	}
}

func TestMembersOf(t *testing.T) {
	cases := []genMemberCase{
		{name: "record", expr: "rec", goNames: []string{"A", "B", "C"}, offsets: []int{0, 4, 16}},
		{name: "tuple", expr: "tuple<u8, u32>", goNames: []string{"F0", "F1"}, offsets: []int{0, 4}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

const fixtureHead = "package a:b@1.0.0;\n"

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
		t.Fatalf("load: %v", err)
	}
	return loaded
}

func interfaceOf(
	t *testing.T,
	defs string,
	expr string,
) *model.Interface {
	t.Helper()
	source := fixtureHead + "interface i {\n" + defs + "\nf: func(x: " + expr + ");\n}"
	loaded := loadFixture(t, map[string]string{"pkg/a.wit": source})
	iface, found := loaded.Interface("a:b/i@1.0.0")
	if !found {
		t.Fatal("interface i not found")
	}
	return iface
}

func typeOf(
	t *testing.T,
	defs string,
	expr string,
) *model.Type {
	t.Helper()
	return interfaceOf(t, defs, expr).Funcs[0].Params[0].Type
}
