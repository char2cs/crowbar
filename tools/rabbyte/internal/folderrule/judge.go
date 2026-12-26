package folderrule

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
)

const (
	folderRule     = 15
	maxSources     = 7
	firstLine      = 1
	crowdedMessage = "folder holds %d source files; at most %d, split by concept into sub-packages"
	lonelyMessage  = "folder holds a single source file; merge it into the concept that owns it"
	testsMessage   = "test-only folder holds %d test files; at most %d, split by concept into sub-packages"
	emptyMessage   = "folder holds no source file and only groups sub-folders; merge or remove the grouping folder"
)

func Judge(
	root string,
	sources map[string][]string,
	isModule func(dir string) bool,
) (findings []finding.Finding) {
	findings = append(findings, crowded(sources)...)
	findings = append(findings, lonely(sources)...)
	return append(findings, grouping(root, sources, isModule)...)
}

func crowded(sources map[string][]string) (findings []finding.Finding) {
	for _, dir := range slices.Sorted(maps.Keys(sources)) {
		if len(sources[dir]) > maxSources {
			message := fmt.Sprintf(crowdedMessage, len(sources[dir]), maxSources)
			findings = append(findings, folderFinding(dir, message))
		}
	}
	return findings
}

func crowdedTests(
	sources map[string][]string,
	tests map[string][]string,
) (findings []finding.Finding) {
	for _, dir := range slices.Sorted(maps.Keys(tests)) {
		if len(sources[dir]) == 0 && len(tests[dir]) > maxSources {
			message := fmt.Sprintf(testsMessage, len(tests[dir]), maxSources)
			findings = append(findings, folderFinding(dir, message))
		}
	}
	return findings
}

func lonely(sources map[string][]string) (findings []finding.Finding) {
	for _, dir := range slices.Sorted(maps.Keys(sources)) {
		if len(sources[dir]) == 1 && !exemptSingleFile(dir, sources[dir][0]) {
			findings = append(findings, folderFinding(dir, lonelyMessage))
		}
	}
	return findings
}

func grouping(
	root string,
	sources map[string][]string,
	isModule func(dir string) bool,
) (findings []finding.Finding) {
	ancestors := map[string]bool{}
	for dir := range sources {
		for parent := filepath.Dir(dir); within(root, parent); parent = filepath.Dir(parent) {
			ancestors[parent] = true
		}
	}
	for _, dir := range slices.Sorted(maps.Keys(ancestors)) {
		if len(sources[dir]) == 0 && !allowedGrouping(dir, isModule) {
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
