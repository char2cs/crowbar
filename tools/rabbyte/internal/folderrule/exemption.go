package folderrule

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/treerule"
)

const (
	routesDir    = "app/panes/src/routes"
	featuresDir  = "app/panes/src/features"
	swiftSources = "Sources"
	adaptersDir  = "adapters"
	apiDir       = "api"
)

func exemptGrouping(dir string) bool {
	slashed := filepath.ToSlash(dir)
	return slices.ContainsFunc(groupingExemptions(), func(exempt string) bool {
		return pathIs(slashed, exempt)
	}) ||
		filepath.Base(slashed) == swiftSources ||
		namedInTree(slashed) ||
		pathUnder(slashed, routesDir) ||
		pathParentIs(slashed, featuresDir)
}

func namedInTree(dir string) bool {
	relative, ok := strings.CutPrefix(dir, apiDir+"/")
	return ok && slices.ContainsFunc(treerule.Directories(), func(named string) bool {
		return named == relative || strings.HasPrefix(named, relative+"/")
	})
}

func exemptSingleFile(
	dir string,
	file string,
) bool {
	slashed := filepath.ToSlash(dir)
	return slices.Contains(entryFiles(), file) ||
		filepath.Base(slashed) == adaptersDir ||
		pathIs(slashed, xcodeStubDir()) ||
		pathUnder(slashed, routesDir)
}

func groupingExemptions() []string {
	return []string{
		"api/route",
		"api/route/resource",
		"api/route/capability",
		"api/route/system",
		"extensions",
		"extensions/git/tests",
		featuresDir,
		"app/desktop",
		"app/mobile",
		"app/mobile/icons-compiler",
		"app/panes/src/lib",
	}
}

func entryFiles() []string {
	return []string{"build.rs", "Package.swift"}
}

func xcodeStubDir() string {
	return "app/mobile/icons-compiler/icons-compiler"
}

func pathIs(
	path string,
	exempt string,
) bool {
	return path == exempt
}

func pathUnder(
	path string,
	exempt string,
) bool {
	return strings.Contains("/"+path+"/", "/"+exempt+"/")
}

func pathParentIs(
	path string,
	exempt string,
) bool {
	return pathIs(filepath.ToSlash(filepath.Dir(path)), exempt)
}
