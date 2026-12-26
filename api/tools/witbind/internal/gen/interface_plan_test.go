package gen_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/spec"
)

const planWit = `
interface i {
  record rec { a: u8 }
  open: func(r: rec) -> rec;
}
world w { import i; }
`

func TestInterfacePlanFilesLayOutOnePackagePerInterface(t *testing.T) {
	loaded := loadFixture(t, map[string]string{"pkg/a.wit": fixtureHead + planWit})

	files, err := gen.Build(loaded, spec.Options{Package: genPackageName, Import: genImportPath, World: fixtureWorld})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	found := map[string]bool{}
	for _, file := range files {
		found[file.Name] = true
	}
	for _, want := range []string{"i/iface_witbind.go", "i/codec_witbind.go", "world_witbind.go"} {
		if !found[want] {
			t.Fatalf("%s was not generated", want)
		}
	}
}
