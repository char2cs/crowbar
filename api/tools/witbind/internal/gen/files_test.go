package gen

import (
	"strings"
	"testing"
)

func TestGenerateFileNames(t *testing.T) {
	var names []string
	for _, file := range generateReal(t) {
		names = append(names, file.Name)
	}
	joined := strings.Join(names, " ")
	for _, want := range []string{"abi_witbind.go", "codec_witbind.go", "world_witbind.go", "folders_witbind.go", "guest_witbind.go", "types_witbind.go", "tuple_witbind.go"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("files = %s, missing %s", joined, want)
		}
	}
}
