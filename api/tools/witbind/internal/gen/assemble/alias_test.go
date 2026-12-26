package assemble_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/assemble"
)

func TestSource(t *testing.T) {
	const unit = "type Rec struct{ A uint8 }\n\ntype hidden int\n\ntype Shape interface{ isShape() }\n\nfunc (Rec) isShape() {}\n"
	got, err := assemble.Alias("types", unit)
	if err != nil {
		t.Fatalf("Source: %v", err)
	}
	if want := "type (\n\tRec = types.Rec\n\tShape = types.Shape\n)\n"; got != want {
		t.Fatalf("source = %q, want %q", got, want)
	}
}

func TestSourceRejectsBrokenUnit(t *testing.T) {
	if _, err := assemble.Alias("types", "type {"); err == nil || !strings.Contains(err.Error(), "parse") {
		t.Fatalf("err = %v", err)
	}
}
