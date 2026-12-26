package folderrule

import (
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/structurerule"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/walk"
)

func Run(roots []string) (
	findings []finding.Finding,
	err error,
) {
	for _, root := range roots {
		found, err := scanRoot(root)
		if err != nil {
			return nil, err
		}
		findings = append(findings, found...)
	}
	return finding.Unique(findings), nil
}

func scanRoot(root string) (
	findings []finding.Finding,
	err error,
) {
	paths, err := walk.Files([]string{root}, acceptAll)
	if err != nil {
		return nil, fmt.Errorf("folders: %w", err)
	}
	sources := map[string][]string{}
	tests := map[string][]string{}
	var dirs []string
	for _, path := range paths {
		dir := filepath.Dir(path)
		dirs = append(dirs, dir)
		if isExternal(filepath.ToSlash(path)) {
			continue
		}
		relative := relativeTo(root, path)
		if IsSource(relative) {
			sources[dir] = append(sources[dir], filepath.Base(path))
		}
		if isCountedTest(relative) {
			tests[dir] = append(tests[dir], filepath.Base(path))
		}
	}
	findings = append(findings, Judge(root, sources, isModuleRoot)...)
	findings = append(findings, crowdedTests(sources, tests)...)
	return append(findings, structurerule.Judge(root, dirs)...), nil
}

func acceptAll(string) bool {
	return true
}
