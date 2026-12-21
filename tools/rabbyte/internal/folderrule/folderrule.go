package folderrule

import (
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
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
	paths, err := walk.Files([]string{root}, sourceIn(root))
	if err != nil {
		return nil, fmt.Errorf("folders: %w", err)
	}
	sources := map[string][]string{}
	for _, path := range paths {
		dir := filepath.Dir(path)
		sources[dir] = append(sources[dir], filepath.Base(path))
	}
	return Judge(root, sources, isModuleRoot), nil
}
