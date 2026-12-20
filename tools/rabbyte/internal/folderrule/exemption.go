package folderrule

import (
	"path/filepath"
	"slices"
	"strings"
)

const (
	routesDir    = "app/panes/src/routes"
	featuresDir  = "app/panes/src/features"
	swiftSources = "Sources"
	adaptersDir  = "adapters"
)

func exemptGrouping(dir string) bool {
	slashed := filepath.ToSlash(dir)
	return slices.ContainsFunc(groupingExemptions(), func(exempt string) bool {
		return pathIs(slashed, exempt)
	}) ||
		filepath.Base(slashed) == swiftSources ||
		pathUnder(slashed, routesDir) ||
		pathParentIs(slashed, featuresDir)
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
		"api/internal/domain",
		"api/internal/core",
		"api/internal/adapter",
		"api/internal/engine",
		"api/internal/app",
		"api/internal/engine/workbench",
		"api/internal/app/flow",
		"api/internal/app/access",
		"api/route",
		"api/route/resource",
		"api/route/capability",
		"api/route/system",
		"api/tests",
		"extensions",
		"extensions/git/tests",
		featuresDir,
		"app/mobile",
		"app/mobile/icons-compiler",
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
