package crossrule

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/folderpath"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/walk"
)

const (
	workFile         = "go.work"
	workspaceMessage = "go.work joins top-level folders"
)

func inspectWorkspaces(dir string) (
	findings []finding.Finding,
	err error,
) {
	files, err := walk.Files([]string{dir}, walk.Suffix(workFile))
	if err != nil {
		return nil, err
	}
	for _, file := range files {
		found, err := escapingUses(dir, file)
		if err != nil {
			return nil, err
		}
		findings = append(findings, found...)
	}
	return findings, nil
}

func escapingUses(
	dir string,
	file string,
) (
	findings []finding.Finding,
	err error,
) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("crossfolder: read: %w", err)
	}
	for number, line := range strings.Split(string(data), "\n") {
		findings = append(findings, escapingFields(dir, file, number+1, line)...)
	}
	return findings, nil
}

func escapingFields(
	dir string,
	file string,
	number int,
	line string,
) (findings []finding.Finding) {
	for _, field := range strings.Fields(line) {
		if strings.HasPrefix(field, relativePrefix) && folderpath.Escapes(dir, filepath.Dir(file), field) {
			findings = append(findings, report(file, number, pathMessage, field))
		}
	}
	return findings
}

func rootWorkspace(root string) (findings []finding.Finding) {
	file := filepath.Join(root, workFile)
	if _, err := os.Stat(file); err != nil {
		return nil
	}
	return []finding.Finding{{Path: file, Line: 1, Rule: crossRule, Message: workspaceMessage}}
}
