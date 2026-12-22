package coverage

import (
	"io/fs"
	"regexp"
	"strings"
)

const (
	goExt        = ".go"
	goTestSuffix = "_test.go"
	goBindings   = "internal/bindings"
	goImport     = `(?m)^\s*(?:([A-Za-z_][A-Za-z0-9_]*)\s+)?"[^"]*/bindings/crowbar/extension/([a-z][a-z0-9-]*)"`
)

func goSources(
	source fs.FS,
) (
	text string,
	err error,
) {
	var out strings.Builder
	err = fs.WalkDir(source, ".", func(
		path string,
		entry fs.DirEntry,
		walkErr error,
	) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return skipped(path, entry.Name())
		}
		if !isGuestSource(path) {
			return nil
		}
		body, readErr := fs.ReadFile(source, path)
		out.Write(body)
		out.WriteByte('\n')
		return readErr
	})
	return out.String(), err
}

func skipped(
	path string,
	name string,
) error {
	if path == goBindings || name == nodeModule {
		return fs.SkipDir
	}
	return nil
}

func isGuestSource(
	path string,
) bool {
	return strings.HasSuffix(path, goExt) && !strings.HasSuffix(path, goTestSuffix)
}

func (f coverageWit) calledFromGo(
	guest string,
) bool {
	name := goName(f.name)
	if f.method {
		return regexp.MustCompile(`\.` + name + `\(`).MatchString(guest)
	}
	for _, alias := range goAliases(guest, f.iface) {
		if regexp.MustCompile(`\b` + regexp.QuoteMeta(alias) + `\.` + name + `\(`).MatchString(guest) {
			return true
		}
	}
	return false
}

func goAliases(
	guest string,
	iface string,
) (
	aliases []string,
) {
	for _, found := range regexp.MustCompile(goImport).FindAllStringSubmatch(guest, -1) {
		if found[2] != iface {
			continue
		}
		alias := found[1]
		if alias == "" {
			alias = strings.ReplaceAll(iface, witSeparator, "")
		}
		aliases = append(aliases, alias)
	}
	return aliases
}

func goName(
	name string,
) string {
	var out strings.Builder
	for _, part := range strings.Split(name, guestSeparator) {
		out.WriteString(strings.ToUpper(part[:1]) + part[1:])
	}
	return out.String()
}
