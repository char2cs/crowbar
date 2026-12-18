package lexer

import (
	"path/filepath"
	"strings"
)

const (
	makefileName      = "Makefile"
	dockerfileName    = "Dockerfile"
	goModName         = "go.mod"
	declarationSuffix = ".d.ts"
)

func For(path string) (
	scan Scanner,
	ok bool,
) {
	base := filepath.Base(path)
	if scan, ok = byName(base); ok {
		return scan, true
	}
	return byExtension(filepath.Ext(base))
}

func byName(base string) (
	scan Scanner,
	ok bool,
) {
	switch {
	case base == makefileName:
		return Shell, true
	case base == goModName:
		return GoMod, true
	case strings.HasSuffix(base, declarationSuffix):
		return Declaration, true
	case base == dockerfileName || strings.HasPrefix(base, dockerfileName+".") || strings.HasSuffix(base, "."+dockerfileName):
		return Dockerfile, true
	}
	return nil, false
}

func byExtension(extension string) (
	scan Scanner,
	ok bool,
) {
	switch extension {
	case ".rs":
		return Rust, true
	case ".ts", ".mts", ".cts", ".js", ".mjs", ".cjs":
		return Script, true
	case ".tsx", ".jsx":
		return JSX, true
	case ".py":
		return Python, true
	case ".awk":
		return Awk, true
	case ".swift":
		return Swift, true
	case ".html", ".htm":
		return HTML, true
	case ".astro":
		return Astro, true
	case ".c", ".h", ".m", ".mm":
		return C, true
	case ".sql":
		return SQL, true
	case ".css":
		return CSS, true
	case ".wit":
		return WIT, true
	case ".yml", ".yaml":
		return YAML, true
	case ".toml":
		return TOML, true
	case ".sh", ".bash", ".mk":
		return Shell, true
	}
	return nil, false
}
