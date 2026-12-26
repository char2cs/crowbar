package planrule

import (
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/folderrule"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/structurerule"
)

const (
	planRoot     = "."
	testdataName = "testdata"
)

func folderFindings(loaded plan) (findings []finding.Finding) {
	judged := folderrule.Judge(planRoot, sourceFiles(loaded.Folders), moduleRoots(loaded.Folders))
	for _, found := range judged {
		if _, planned := loaded.Folders[found.Path]; planned {
			findings = append(findings, found)
		}
	}
	return append(findings, structurerule.Judge(planRoot, slices.Collect(maps.Keys(loaded.Folders)))...)
}

func sourceFiles(folders map[string][]string) (sources map[string][]string) {
	sources = map[string][]string{}
	for dir, files := range folders {
		if slices.Contains(strings.Split(dir, "/"), testdataName) {
			continue
		}
		if found := onlySources(dir, files); len(found) > 0 {
			sources[dir] = found
		}
	}
	return sources
}

func onlySources(
	dir string,
	files []string,
) (sources []string) {
	for _, file := range files {
		if folderrule.IsSource(path.Join(dir, file)) {
			sources = append(sources, file)
		}
	}
	return sources
}

func moduleRoots(folders map[string][]string) func(dir string) bool {
	return func(dir string) bool {
		return slices.ContainsFunc(folders[dir], func(file string) bool {
			return slices.Contains(folderrule.ModuleFiles(), file)
		})
	}
}
