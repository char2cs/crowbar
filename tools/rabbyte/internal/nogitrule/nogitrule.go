package nogitrule

import (
	"fmt"
	"go/ast"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gomod"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	nogitRule         = 17
	errorPrefix       = "nogit"
	internalDir       = "internal"
	forbiddenImport   = "engine/git"
	quoteChars        = "\"`"
	identifierMessage = "identifier %s names the git concept %s; git belongs to extensions/git"
	importMessage     = "import %s reaches the git engine; git belongs to extensions/git"
)

func Run(
	roots []string,
	allowed Allowance,
) (
	findings []finding.Finding,
	err error,
) {
	for _, root := range roots {
		inspected, inspectErr := inspectRoot(root, allowed)
		if inspectErr != nil {
			return nil, inspectErr
		}
		findings = append(findings, inspected...)
	}
	return finding.Unique(findings), nil
}

func inspectRoot(
	root string,
	allowed Allowance,
) (
	findings []finding.Finding,
	err error,
) {
	if !isGoRoot(root) {
		return inspectSources(root, allowed)
	}
	if _, err := gomod.Module(root); err != nil {
		return nil, fmt.Errorf("%s: %w", errorPrefix, err)
	}
	packages, err := source.Load([]string{filepath.Join(root, internalDir)})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", errorPrefix, err)
	}
	for _, pkg := range packages {
		inspected, inspectErr := inspectPackage(root, pkg, allowed)
		if inspectErr != nil {
			return nil, inspectErr
		}
		findings = append(findings, inspected...)
	}
	return findings, nil
}

func inspectPackage(
	root string,
	pkg *source.Package,
	allowed Allowance,
) (
	findings []finding.Finding,
	err error,
) {
	for _, file := range pkg.Files {
		inspected, inspectErr := inspectFile(root, file, allowed)
		if inspectErr != nil {
			return nil, inspectErr
		}
		findings = append(findings, inspected...)
	}
	return findings, nil
}

func inspectFile(
	root string,
	file *source.File,
	allowed Allowance,
) (
	findings []finding.Finding,
	err error,
) {
	if file.IsTest() {
		return nil, nil
	}
	relative, err := filepath.Rel(root, file.Path)
	if err != nil {
		return nil, fmt.Errorf("%s: relative %s: %w", errorPrefix, file.Path, err)
	}
	findings = append(findings, importFindings(file)...)
	findings = append(findings, identifierFindings(file, filepath.ToSlash(relative), allowed)...)
	return findings, nil
}

func importFindings(file *source.File) (findings []finding.Finding) {
	for _, spec := range file.AST.Imports {
		path := strings.Trim(spec.Path.Value, quoteChars)
		if strings.Contains(path, forbiddenImport) {
			findings = append(findings, file.Finding(spec.Pos(), nogitRule, fmt.Sprintf(importMessage, path)))
		}
	}
	return findings
}

func identifierFindings(
	file *source.File,
	relative string,
	allowed Allowance,
) (findings []finding.Finding) {
	ast.Inspect(file.AST, func(node ast.Node) bool {
		ident, ok := node.(*ast.Ident)
		if ok {
			findings = append(findings, identifierFinding(file, relative, ident, allowed)...)
		}
		return true
	})
	return findings
}

func identifierFinding(
	file *source.File,
	relative string,
	ident *ast.Ident,
	allowed Allowance,
) []finding.Finding {
	term := forbiddenTerm(ident.Name)
	if term == "" || allowed.Allows(relative, ident.Name) {
		return nil
	}
	message := fmt.Sprintf(identifierMessage, ident.Name, term)
	return []finding.Finding{file.Finding(ident.Pos(), nogitRule, message)}
}

func forbiddenTerm(name string) string {
	for _, term := range denylist() {
		if strings.Contains(name, term) {
			return term
		}
	}
	return ""
}

func denylist() []string {
	return []string{
		"Branch",
		"Worktree",
		"PullRequest",
		"Rebase",
		"ForkParent",
		"RepoID",
		"WorkspaceID",
		"OwnsWorkspace",
		"PRUrl",
	}
}
