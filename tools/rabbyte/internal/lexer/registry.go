package lexer

import (
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/awk"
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
		return shell.Dockerfile, true
	}
	return nil, false
}

func byExtension(extension string) (
	scan Scanner,
	ok bool,
) {
	scan, ok = extensionScanners()[extension]
	return scan, ok
}

func extensionScanners() map[string]Scanner {
	return map[string]Scanner{
		".rs":    rust.Scan,
		".ts":    script.Scan,
		".mts":   script.Scan,
		".cts":   script.Scan,
		".js":    script.Scan,
		".mjs":   script.Scan,
		".cjs":   script.Scan,
		".tsx":   script.JSX,
		".jsx":   script.JSX,
		".py":    python.Scan,
		".awk":   awk.Scan,
		".swift": swift.Scan,
		".html":  markup.HTML,
		".htm":   markup.HTML,
		".astro": markup.Astro,
		".c":     slash.Line,
		".h":     slash.Line,
		".m":     slash.Line,
		".mm":    slash.Line,
		".sql":   sql.Scan,
		".css":   slash.Block,
		".wit":   slash.Line,
		".yml":   yaml.Scan,
		".yaml":  yaml.Scan,
		".toml":  toml.Scan,
		".sh":    shell.Scan,
		".bash":  shell.Scan,
		".mk":    shell.Scan,
	}
}
