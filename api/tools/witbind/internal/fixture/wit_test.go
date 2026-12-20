package fixture_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/fixture"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/model"
)

func TestFS(t *testing.T) {
	files := fixture.FS(map[string]string{"a/b.wit": "content"})
	if got := string(files["a/b.wit"].Data); got != "content" {
		t.Fatalf("data = %q", got)
	}
}

func TestInterfaceAndType(t *testing.T) {
	iface := fixture.Interface(t, "record rec { a: u8 }", "rec")
	if len(iface.Types) != 1 || iface.Types[0].Name != "rec" {
		t.Fatalf("types = %+v", iface.Types)
	}
	if got := fixture.Type(t, "", "list<u8>"); got.Kind != model.KindList {
		t.Fatalf("kind = %v", got.Kind)
	}
}
