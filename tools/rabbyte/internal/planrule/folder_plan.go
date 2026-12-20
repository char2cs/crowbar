package planrule

import (
	"path"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/folderrule"
)

const (
	planRoot     = "."
	testdataName = "testdata"
)

func folderFindings(loaded plan) (findings []finding.Finding) {
	judged := folderrule.Judge(planRoot, sourceCounts(loaded.Folders), moduleRoots(loaded.Folders))
	for _, found := range judged {
		if _, planned := loaded.Folders[found.Path]; planned {
			findings = append(findings, found)
		}
	}
	return findings
}

func sourceCounts(folders map[string][]string) (counts map[string]int) {
	counts = map[string]int{}
	for dir, files := range folders {
		if slices.Contains(strings.Split(dir, "/"), testdataName) {
			continue
		}
		counts[dir] += countSources(dir, files)
	}
	for dir, count := range counts {
		if count == 0 {
			delete(counts, dir)
		}
	}
	return counts
}

func countSources(
	dir string,
	files []string,
) (count int) {
	for _, file := range files {
		if folderrule.IsSource(path.Join(dir, file)) {
			count++
		}
	}
	return count
}

func moduleRoots(folders map[string][]string) func(dir string) bool {
	return func(dir string) bool {
		return slices.ContainsFunc(folders[dir], func(file string) bool {
			return slices.Contains(folderrule.ModuleFiles(), file)
		})
	}
}
