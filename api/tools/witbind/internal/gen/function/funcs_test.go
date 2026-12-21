package function

import (
	"testing"
	"testing/fstest"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/contract"
)

const genFuncsWit = `
interface i {
  resource conn {
    constructor(host: string);
    open: static func() -> conn;
    send: func(data: list<u8>) -> u32;
  }
  ping: func();
}
`

type genFuncWant struct {
	wire string
	goN  string
	self bool
}

func TestFuncsOf(t *testing.T) {
	contract := loadFixture(t, map[string]string{"pkg/a.wit": fixtureHead + genFuncsWit})
	iface, _ := contract.Interface("a:b/i@1.0.0")
	wants := []genFuncWant{
		{wire: "ping", goN: "Ping"},
		{wire: "[constructor]conn", goN: "NewIConn"},
		{wire: "[static]conn.open", goN: "IConnOpen"},
		{wire: "[method]conn.send", goN: "Send", self: true},
	}
	funcs := FuncsOf(iface)
	if len(funcs) != len(wants) {
		t.Fatalf("funcs = %d, want %d", len(funcs), len(wants))
	}
	for index, want := range wants {
		got := funcs[index]
		have := genFuncWant{wire: got.Wire, goN: got.Go, self: got.HasSelf()}
		if have != want {
			t.Fatalf("func %d = %+v, want %+v", index, have, want)
		}
	}
	if len(ResourcesOf(iface)) != 1 {
		t.Fatalf("resources = %d", len(ResourcesOf(iface)))
	}
}

const (
	fixtureHead = "package a:b@1.0.0;\n"
)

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
