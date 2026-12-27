package scan_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
)

func scanned(
	t *testing.T,
	text string,
) (outline scan.Outline) {
	t.Helper()
	reading := scan.NewOutline()
	if _, err := reading.Write([]byte(text)); err != nil {
		t.Fatal(err)
	}
	return reading.Outline()
}

func TestAnOutlineIsHeldWithoutPointersToItsFiles(t *testing.T) {
	outline := reflect.TypeFor[scan.Outline]()
	for i := range outline.NumField() {
		field := outline.Field(i)
		if held := field.Type.Elem(); holdsPointers(held) {
			t.Fatalf("%s holds %s, which the collector has to follow for each file", field.Name, held)
		}
	}
}

func holdsPointers(held reflect.Type) bool {
	if held.Kind() == reflect.Struct {
		return slices.ContainsFunc(reflect.VisibleFields(held), func(field reflect.StructField) bool {
			return holdsPointers(field.Type)
		})
	}
	return !slices.Contains([]reflect.Kind{reflect.Int, reflect.Bool, reflect.Uint8}, held.Kind())
}

func TestTheSizeOfAnOutlineGrowsWithItsText(t *testing.T) {
	const file = "diff --git a/NAME b/NAME\n--- a/NAME\n+++ b/NAME\n@@ -1 +1 @@\n-a\n+b\n"
	short := scanned(t, strings.ReplaceAll(file, "NAME", "a")).Size()
	long := scanned(t, strings.ReplaceAll(file, "NAME", "a/longer/path")).Size()
	twice := scanned(t, strings.ReplaceAll(file+file, "NAME", "a")).Size()

	if long != short+len("/longer/path") {
		t.Fatalf("longer path = %d bytes, want %d", long, short+len("/longer/path"))
	}
	if twice != 2*short {
		t.Fatalf("two files = %d bytes, want %d", twice, 2*short)
	}
}
