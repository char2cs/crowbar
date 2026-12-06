package witbind

import (
	"strings"
	"testing"
)

func TestGenAssemble(t *testing.T) {
	file, err := genAssemble("x.go", "pkg", "func f() { fmt.Println() }\n")
	if err != nil {
		t.Fatalf("genAssemble: %v", err)
	}
	text := string(file.Content)
	if file.Name != "x.go" {
		t.Fatalf("name = %s", file.Name)
	}
	if !strings.HasPrefix(text, "package pkg\n") {
		t.Fatalf("file = %s", text)
	}
	if !strings.Contains(text, `"fmt"`) {
		t.Fatalf("file lacks fmt import: %s", text)
	}
}

func TestGenAssembleRejectsInvalidSource(t *testing.T) {
	if _, err := genAssemble("x.go", "pkg", "func ("); err == nil {
		t.Fatal("invalid source must fail formatting")
	}
}
