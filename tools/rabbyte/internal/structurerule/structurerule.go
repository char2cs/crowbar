package structurerule

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/treerule"
)

const (
	folderRule = 15
	firstLine  = 1
)

func Judge(
	root string,
	dirs []string,
) (findings []finding.Finding) {
	for _, dir := range dirs {
		if skipped(dir) {
			continue
		}
		findings = append(findings, judgePath(root, dir)...)
	}
	return finding.Unique(findings)
}

func judgePath(
	root string,
	dir string,
) (findings []finding.Finding) {
	internals := internalSegments(root)
	for _, prefix := range prefixes(root, dir) {
		if filepath.Clean(prefix) != filepath.Clean(root) && filepath.Base(prefix) == internalName {
			internals++
		}
		findings = append(findings, bucketFinding(prefix)...)
		findings = append(findings, depthFinding(prefix, internals)...)
	}
	return findings
}

func prefixes(
	root string,
	dir string,
) (paths []string) {
	clean := filepath.Clean(dir)
	for parent := clean; within(root, parent); parent = filepath.Dir(parent) {
		paths = append(paths, parent)
	}
	if within(root, clean) {
		paths = append(paths, filepath.Clean(root))
	}
	slices.Reverse(paths)
	return paths
}

func within(
	root string,
	dir string,
) bool {
	relative, err := filepath.Rel(root, dir)
	return err == nil && relative != "." && !strings.HasPrefix(relative, "..")
}

func internalSegments(path string) (count int) {
	for _, segment := range strings.Split(filepath.ToSlash(filepath.Clean(path)), "/") {
		if segment == internalName {
			count++
		}
	}
	return count
}

func skipped(dir string) bool {
	slashed := "/" + filepath.ToSlash(dir) + "/"
	return slices.ContainsFunc(skippedNames(), func(name string) bool {
		return strings.Contains(slashed, "/"+name+"/")
	}) || slices.ContainsFunc(externalTrees(), func(tree string) bool {
		return strings.Contains(slashed, "/"+tree+"/")
	})
}

func skippedNames() []string {
	return []string{"testdata", "fixtures", "__fixtures__", "node_modules"}
}

func externalTrees() []string {
	return append([]string{
		"app/desktop/crates/gradient",
		"app/desktop/crates/themepicker",
	}, treerule.Vendored()...)
}
