package gen_test

import (
	"path/filepath"
	"strings"
	"testing"
)

const (
	genMaxFilesPerPackage = 6
	genMaxLinesPerFile    = 500
)

func TestGenerateKeepsPackagesAndFilesSmall(t *testing.T) {
	counts := make(map[string]int)
	for _, file := range generateReal(t, genImportPath) {
		counts[filepath.Dir(file.Name)]++
		if lines := strings.Count(string(file.Content), "\n"); lines > genMaxLinesPerFile {
			t.Errorf("%s has %d lines", file.Name, lines)
		}
	}
	for dir, count := range counts {
		if count > genMaxFilesPerPackage {
			t.Errorf("%s holds %d files", dir, count)
		}
	}
}

func TestGenerateSplitsOversizedInterface(t *testing.T) {
	names := make(map[string]bool)
	for _, file := range generateReal(t, genImportPath) {
		names[file.Name] = true
	}
	for _, want := range []string{"types/lift/alias_witbind.go", "types/lower/alias_witbind.go", "fs/codec_witbind.go"} {
		if !names[want] {
			t.Errorf("missing %s", want)
		}
	}
}
