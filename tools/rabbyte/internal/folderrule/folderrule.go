package folderrule

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/walk"
)

const (
	folderRule     = 15
	maxSources     = 6
	firstLine      = 1
	crowdedMessage = "folder holds %d source files; at most %d, split by concept into sub-packages"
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
	counts := map[string]int{}
	for _, path := range paths {
		counts[filepath.Dir(path)]++
	}
	for _, dir := range slices.Sorted(maps.Keys(counts)) {
		if counts[dir] > maxSources {
			message := fmt.Sprintf(crowdedMessage, counts[dir], maxSources)
			findings = append(findings, finding.Finding{Path: dir, Line: firstLine, Rule: folderRule, Message: message})
		}
	}
	return findings, nil
}
