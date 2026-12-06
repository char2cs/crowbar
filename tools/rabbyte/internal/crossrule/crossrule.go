package crossrule

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/folderpath"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/goimport"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gomod"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/quoted"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/walk"
)

const (
	crossRule       = 16
	goModFile       = "go.mod"
	relativePrefix  = "."
	moduleSeparator = "/"
	manifestFile    = "Cargo.toml"
	manifestDirKey  = `env!("CARGO_MANIFEST_DIR")`
	moduleMessage   = "imports %s from another top-level folder"
	pathMessage     = "reaches %s outside its top-level folder"
)

func folders() []string {
	return []string{"api", "app", "extensions"}
}

func syntaxes() []syntax {
	return []syntax{
		{
			accept: walk.Suffix(manifestFile),
			keys:   []string{"path="},
		},
		{
			accept:       walk.Suffix(manifestFile),
			anyValue:     true,
			relativeOnly: true,
		},
		{
			accept:       walk.Suffix(".go"),
			anyValue:     true,
			relativeOnly: true,
			siblingOnly:  true,
		},
		{
			accept:       walk.Suffix(".rs"),
			keys:         []string{"#[path=", "include!(", "include_str!(", "include_bytes!(", "read_to_string(", "fs::read(", "File::open(", "Path::new(", "PathBuf::from(", "join("},
			relativeOnly: true,
		},
		{
			accept:        walk.Suffix(".rs"),
			keys:          []string{manifestDirKey + ",", manifestDirKey + ").join("},
			prefixes:      []string{"/", ""},
			relativeOnly:  true,
			crateRelative: true,
		},
		{
			accept:       walk.Suffix(".ts", ".tsx", ".mts", ".cts", ".js", ".jsx", ".mjs", ".cjs"),
			keys:         []string{"from", "import", "import(", "require(", "readFileSync(", "readFile(", "readdirSync(", "readdir(", "existsSync(", "statSync(", "createReadStream(", "new URL(", "join(", "resolve(", "join(__dirname,", "resolve(__dirname,", "join(import.meta.dirname,", "resolve(import.meta.dirname,", "join(process.cwd(),", "resolve(process.cwd(),"},
			relativeOnly: true,
		},
		{
			accept:   walk.Suffix("package.json"),
			anyValue: true,
			prefixes: []string{"file:", "link:", "workspace:", "portal:"},
		},
		{
			accept:       isTSConfig,
			anyValue:     true,
			relativeOnly: true,
		},
	}
}

func isTSConfig(path string) bool {
	base := filepath.Base(path)
	return strings.HasPrefix(base, "tsconfig") && strings.HasSuffix(base, ".json")
}

func Run(roots []string) (
	findings []finding.Finding,
	err error,
) {
	for _, root := range roots {
		found, err := inspectRepository(root)
		if err != nil {
			return nil, err
		}
		findings = append(findings, found...)
	}
	return finding.Unique(findings), nil
}

func inspectRepository(root string) (
	findings []finding.Finding,
	err error,
) {
	present := presentFolders(root)
	findings = rootWorkspace(root)
	modules := make(map[string][]string, len(present))
	for _, dir := range present {
		modules[dir], err = modulesIn(dir)
		if err != nil {
			return nil, err
		}
	}
	for _, dir := range present {
		found, err := inspectFolder(dir, foreignModules(modules, dir))
		if err != nil {
			return nil, err
		}
		findings = append(findings, found...)
	}
	return findings, nil
}

func presentFolders(root string) (present []string) {
	for _, name := range folders() {
		dir := filepath.Join(root, name)
		info, err := os.Stat(dir)
		if err == nil && info.IsDir() {
			present = append(present, dir)
		}
	}
	return present
}

func modulesIn(dir string) (
	modules []string,
	err error,
) {
	files, err := walk.Files([]string{dir}, walk.Suffix(goModFile))
	if err != nil {
		return nil, err
	}
	for _, file := range files {
		module, err := gomod.Module(filepath.Dir(file))
		if err != nil {
			return nil, fmt.Errorf("crossfolder: %w", err)
		}
		modules = append(modules, module)
	}
	return modules, nil
}

func foreignModules(
	modules map[string][]string,
	dir string,
) (foreign []string) {
	for other, found := range modules {
		if other != dir {
			foreign = append(foreign, found...)
		}
	}
	return foreign
}

func inspectFolder(
	dir string,
	foreign []string,
) (
	findings []finding.Finding,
	err error,
) {
	imports, err := inspectGo(dir, foreign)
	if err != nil {
		return nil, err
	}
	replaces, err := inspectReplaces(dir)
	if err != nil {
		return nil, err
	}
	workspaces, err := inspectWorkspaces(dir)
	if err != nil {
		return nil, err
	}
	findings = append(append(imports, replaces...), workspaces...)
	for _, language := range syntaxes() {
		found, err := inspectSyntax(dir, language)
		if err != nil {
			return nil, err
		}
		findings = append(findings, found...)
	}
	return findings, nil
}

func inspectGo(
	dir string,
	foreign []string,
) (
	findings []finding.Finding,
	err error,
) {
	imports, err := goimport.Scan(dir)
	if err != nil {
		return nil, fmt.Errorf("crossfolder: %w", err)
	}
	for _, found := range imports {
		findings = append(findings, goFindings(dir, foreign, found)...)
	}
	return findings, nil
}

func goFindings(
	dir string,
	foreign []string,
	found goimport.Import,
) (findings []finding.Finding) {
	base := filepath.Join(dir, filepath.FromSlash(found.Dir))
	if isForeign(found.Path, foreign) {
		findings = append(findings, report(found.File, found.Line, moduleMessage, found.Path))
	}
	if strings.HasPrefix(found.Path, relativePrefix) && folderpath.Escapes(dir, base, found.Path) {
		findings = append(findings, report(found.File, found.Line, pathMessage, found.Path))
	}
	return findings
}

func isForeign(
	importPath string,
	foreign []string,
) bool {
	return slices.ContainsFunc(foreign, func(module string) bool {
		return importPath == module || strings.HasPrefix(importPath, module+moduleSeparator)
	})
}

func inspectReplaces(dir string) (
	findings []finding.Finding,
	err error,
) {
	files, err := walk.Files([]string{dir}, walk.Suffix(goModFile))
	if err != nil {
		return nil, err
	}
	for _, file := range files {
		replaces, err := gomod.LocalReplaces(filepath.Dir(file))
		if err != nil {
			return nil, fmt.Errorf("crossfolder: %w", err)
		}
		findings = append(findings, escapingReplaces(dir, file, replaces)...)
	}
	return findings, nil
}

func escapingReplaces(
	dir string,
	file string,
	replaces []gomod.Local,
) (findings []finding.Finding) {
	for _, replace := range replaces {
		if folderpath.Escapes(dir, filepath.Dir(file), replace.Path) {
			findings = append(findings, report(file, replace.Line, pathMessage, replace.Path))
		}
	}
	return findings
}

func inspectSyntax(
	dir string,
	language syntax,
) (
	findings []finding.Finding,
	err error,
) {
	files, err := walk.Files([]string{dir}, language.accept)
	if err != nil {
		return nil, err
	}
	for _, file := range files {
		found, err := inspectText(dir, file, language)
		if err != nil {
			return nil, err
		}
		findings = append(findings, found...)
	}
	return findings, nil
}

func inspectText(
	dir string,
	file string,
	language syntax,
) (
	findings []finding.Finding,
	err error,
) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("crossfolder: read: %w", err)
	}
	lead := ""
	for number, line := range strings.Split(string(data), "\n") {
		findings = append(findings, inspectLine(dir, file, number+1, lead, line, language)...)
		lead = line
	}
	return findings, nil
}

func inspectLine(
	dir string,
	file string,
	number int,
	lead string,
	line string,
	language syntax,
) (findings []finding.Finding) {
	for _, value := range referencedPaths(lead, line, language) {
		if reaches(dir, file, value, language) {
			findings = append(findings, report(file, number, pathMessage, value))
		}
	}
	return findings
}

func reaches(
	dir string,
	file string,
	value string,
	language syntax,
) bool {
	base := filepath.Dir(file)
	if language.crateRelative {
		base = crateRoot(dir, base)
	}
	if !folderpath.Escapes(dir, base, value) {
		return false
	}
	return !language.siblingOnly || entersSibling(dir, base, value)
}

func crateRoot(
	dir string,
	start string,
) string {
	for current := start; ; current = filepath.Dir(current) {
		if _, err := os.Stat(filepath.Join(current, manifestFile)); err == nil {
			return current
		}
		if current == dir || current == filepath.Dir(current) {
			return start
		}
	}
}

func entersSibling(
	dir string,
	base string,
	value string,
) bool {
	relative, err := filepath.Rel(filepath.Dir(dir), filepath.Join(base, value))
	if err != nil {
		return false
	}
	top, _, _ := strings.Cut(filepath.ToSlash(relative), moduleSeparator)
	return top != filepath.Base(dir) && slices.Contains(folders(), top)
}

func referencedPaths(
	lead string,
	line string,
	language syntax,
) (paths []string) {
	for _, value := range literals(lead, line, language) {
		value, prefixed := stripPrefix(value, language.prefixes)
		relative := strings.HasPrefix(value, relativePrefix)
		relevant := relative || !language.relativeOnly
		if prefixed && relevant {
			paths = append(paths, value)
		}
	}
	return paths
}

func literals(
	lead string,
	line string,
	language syntax,
) []string {
	if language.anyValue {
		return quoted.All(line)
	}
	return quoted.Continued(lead, line, language.keys...)
}

func stripPrefix(
	value string,
	prefixes []string,
) (
	rest string,
	matched bool,
) {
	if len(prefixes) == 0 {
		return value, true
	}
	for _, prefix := range prefixes {
		if remainder, found := strings.CutPrefix(value, prefix); found {
			return remainder, true
		}
	}
	return value, false
}

func report(
	file string,
	line int,
	format string,
	subject string,
) finding.Finding {
	return finding.Finding{Path: file, Line: line, Rule: crossRule, Message: fmt.Sprintf(format, subject)}
}
