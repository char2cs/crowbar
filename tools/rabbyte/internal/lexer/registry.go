package lexer

import (
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/awk"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/dockerfile"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/markup"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/python"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/rust"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/script"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/shell"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/slash"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/sql"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/swift"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/toml"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/yaml"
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
		return shell.Scan, true
	case base == goModName:
		return slash.Line, true
	case strings.HasSuffix(base, declarationSuffix):
		return script.Declaration, true
	case base == dockerfileName || strings.HasPrefix(base, dockerfileName+".") || strings.HasSuffix(base, "."+dockerfileName):
		return dockerfile.Scan, true
	}
	return nil, false
}

func byExtension(extension string) (
	scan Scanner,
	ok bool,
) {
	switch extension {
	case ".rs":
		return rust.Scan, true
	case ".ts", ".mts", ".cts", ".js", ".mjs", ".cjs":
		return script.Scan, true
	case ".tsx", ".jsx":
		return script.JSX, true
	case ".py":
		return python.Scan, true
	case ".awk":
		return awk.Scan, true
	case ".swift":
		return swift.Scan, true
	case ".html", ".htm":
		return markup.HTML, true
	case ".astro":
		return markup.Astro, true
	case ".c", ".h", ".m", ".mm":
		return slash.Line, true
	case ".sql":
		return sql.Scan, true
	case ".css":
		return slash.Block, true
	case ".wit":
		return slash.Line, true
	case ".yml", ".yaml":
		return yaml.Scan, true
	case ".toml":
		return toml.Scan, true
	case ".sh", ".bash", ".mk":
		return shell.Scan, true
	}
	return nil, false
}
