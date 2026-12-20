package folderrule

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/walk"
)

const (
	folderRule     = 15
	maxSources     = 6
	firstLine      = 1
	crowdedMessage = "folder holds %d source files; at most %d, split by concept into sub-packages"
	lonelyMessage  = "folder holds a single source file; merge it into the concept that owns it"
	emptyMessage   = "folder holds no source file and only groups sub-folders; merge or remove the grouping folder"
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
	findings = append(findings, crowded(counts)...)
	findings = append(findings, lonely(counts)...)
	return append(findings, grouping(root, counts)...), nil
}

func crowded(counts map[string]int) (findings []finding.Finding) {
	for _, dir := range slices.Sorted(maps.Keys(counts)) {
		if counts[dir] > maxSources {
			message := fmt.Sprintf(crowdedMessage, counts[dir], maxSources)
			findings = append(findings, folderFinding(dir, message))
		}
	}
	return findings
}

func lonely(counts map[string]int) (findings []finding.Finding) {
	for _, dir := range slices.Sorted(maps.Keys(counts)) {
		if counts[dir] == 1 {
			findings = append(findings, folderFinding(dir, lonelyMessage))
		}
	}
	return findings
}

func grouping(
	root string,
	counts map[string]int,
) (findings []finding.Finding) {
	ancestors := map[string]bool{}
	for dir := range counts {
		for parent := filepath.Dir(dir); within(root, parent); parent = filepath.Dir(parent) {
			ancestors[parent] = true
		}
	}
	for _, dir := range slices.Sorted(maps.Keys(ancestors)) {
		if counts[dir] == 0 && !allowedGrouping(dir) {
			findings = append(findings, folderFinding(dir, emptyMessage))
		}
	}
	return findings
}

func within(
	root string,
	dir string,
) bool {
	relative, err := filepath.Rel(root, dir)
	return err == nil && relative != "." && !strings.HasPrefix(relative, "..")
}

func folderFinding(
	dir string,
	message string,
) finding.Finding {
	return finding.Finding{Path: dir, Line: firstLine, Rule: folderRule, Message: message}
}
