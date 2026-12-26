package nogitrule

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/nogitrule/internal/ident"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/walk"
)

const (
	goModFile  = "go.mod"
	rustSuffix = ".rs"
	tsSuffix   = ".ts"
	tsxSuffix  = ".tsx"
)

func isGoRoot(root string) bool {
	_, err := os.Stat(filepath.Join(root, goModFile))
	return err == nil
}

func inspectSources(
	root string,
	allowed Allowance,
) (
	findings []finding.Finding,
	err error,
) {
	paths, err := walk.Files([]string{root}, walk.Suffix(rustSuffix, tsSuffix, tsxSuffix))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", errorPrefix, err)
	}
	for _, path := range paths {
		inspected, inspectErr := inspectSource(root, path, allowed)
		if inspectErr != nil {
			return nil, inspectErr
		}
		findings = append(findings, inspected...)
	}
	return findings, nil
}

func inspectSource(
	root string,
	path string,
	allowed Allowance,
) (
	findings []finding.Finding,
	err error,
) {
	src, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", errorPrefix, err)
	}
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return nil, fmt.Errorf("%s: relative %s: %w", errorPrefix, path, err)
	}
	for _, found := range ident.Words(src, path) {
		term := forbiddenTerm(found.Name)
		if term == "" || allowed.Allows(filepath.ToSlash(relative), found.Name) {
			continue
		}
		message := fmt.Sprintf(identifierMessage, found.Name, term)
		findings = append(findings, finding.Finding{Path: path, Line: found.Line, Rule: nogitRule, Message: message})
	}
	return findings, nil
}
