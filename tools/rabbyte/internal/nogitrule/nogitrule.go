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
	nogitRule        = 17
	errorPrefix      = "nogit"
	internalDir      = "internal"
	forbiddenImport  = "engine/git"
	quoteChars       = "\"`"
	identifierFormat = "identifier %s names the %s concept %s; %s belongs to %s"
	gitArea          = "git"
	gitOwner         = "extensions/git"
	workflowArea     = "workflow"
	workflowOwner    = "extensions/workflow"
	importMessage    = "import %s reaches the git engine; git belongs to extensions/git"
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
	found, ok := forbiddenTerm(ident.Name)
	if !ok || allowed.Allows(relative, ident.Name) {
		return nil
	}
	return []finding.Finding{file.Finding(ident.Pos(), nogitRule, identifierText(ident.Name, found))}
}

func identifierText(
	name string,
	found term,
) string {
	return fmt.Sprintf(identifierFormat, name, found.area, found.word, found.area, found.owner)
}

func forbiddenTerm(
	name string,
) (
	found term,
	ok bool,
) {
	for _, candidate := range denylist() {
		if strings.Contains(name, candidate.word) {
			return candidate, true
		}
	}
	return term{}, false
}

func denylist() []term {
	return []term{
		{word: "Branch", area: gitArea, owner: gitOwner},
		{word: "Worktree", area: gitArea, owner: gitOwner},
		{word: "PullRequest", area: gitArea, owner: gitOwner},
		{word: "Rebase", area: gitArea, owner: gitOwner},
		{word: "ForkParent", area: gitArea, owner: gitOwner},
		{word: "RepoID", area: gitArea, owner: gitOwner},
		{word: "WorkspaceID", area: gitArea, owner: gitOwner},
		{word: "OwnsWorkspace", area: gitArea, owner: gitOwner},
		{word: "PRUrl", area: gitArea, owner: gitOwner},
		{word: "Workflow", area: workflowArea, owner: workflowOwner},
		{word: "workflow", area: workflowArea, owner: workflowOwner},
	}
}
