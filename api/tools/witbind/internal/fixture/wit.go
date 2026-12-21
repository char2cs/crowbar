package fixture

import (
	"testing"
	"testing/fstest"

	contractpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/contract"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/load"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/model"
)

const (
	TestWorld       = "a:b/w"
	Head            = "package a:b@1.0.0;\n"
	RealContractDir = "../../../../wit/crowbar-extension@1"
)

func FS(files map[string]string) (fsys fstest.MapFS) {
	fsys = fstest.MapFS{}
	for name, content := range files {
		fsys[name] = &fstest.MapFile{Data: []byte(content)}
	}
	return fsys
}

func Load(
	t *testing.T,
	files map[string]string,
) *contractpkg.Contract {
	t.Helper()
	contract, err := load.Load(FS(files), "pkg")
	if err != nil {
		t.Fatalf("LoadWit: %v", err)
	}
	return contract
}

func Interface(
	t *testing.T,
	defs string,
	expr string,
) *model.Interface {
	t.Helper()
	wit := Head + "interface i {\n" + defs + "\nf: func(x: " + expr + ");\n}"
	contract := Load(t, map[string]string{"pkg/a.wit": wit})
	iface, found := contract.Interface("a:b/i@1.0.0")
	if !found {
		t.Fatal("interface i not found")
	}
	return iface
}

func Type(
	t *testing.T,
	defs string,
	expr string,
) *model.Type {
	t.Helper()
	return Interface(t, defs, expr).Funcs[0].Params[0].Type
}
