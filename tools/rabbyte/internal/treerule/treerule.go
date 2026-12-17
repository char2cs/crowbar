package treerule

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gomod"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/treespec"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/walk"
)

const (
	treeRule          = 15
	firstLine         = 1
	testdataDir       = "testdata"
	unexpectedMessage = "directory %s is not in the RFC tree"
	missingMessage    = "RFC tree directory %s does not exist"
)

func Run(roots []string) (
	findings []finding.Finding,
	err error,
) {
	return run(roots, unexpected)
}

func RunComplete(roots []string) (
	findings []finding.Finding,
	err error,
) {
	return run(roots, unexpected, missing)
}

func run(
	roots []string,
	scans ...func(root string) ([]finding.Finding, error),
) (
	findings []finding.Finding,
	err error,
) {
	for _, root := range roots {
		found, err := scanRoot(root, scans)
		if err != nil {
			return nil, err
		}
		findings = append(findings, found...)
	}
	return finding.Unique(findings), nil
}

func scanRoot(
	root string,
	scans []func(root string) ([]finding.Finding, error),
) (
	findings []finding.Finding,
	err error,
) {
	if _, err := gomod.Module(root); err != nil {
		return nil, fmt.Errorf("tree: %w", err)
	}
	for _, each := range scans {
		found, err := each(root)
		if err != nil {
			return nil, err
		}
		findings = append(findings, found...)
	}
	return findings, nil
}

func unexpected(root string) (
	findings []finding.Finding,
	err error,
) {
	paths, err := walk.GoFiles([]string{root})
	if err != nil {
		return nil, err
	}
	dirs, err := packageDirs(root, paths)
	if err != nil {
		return nil, err
	}
	allowed := treespec.Allowed()
	for _, dir := range dirs {
		if !slices.Contains(allowed, dir) && !isExcluded(dir) {
			message := fmt.Sprintf(unexpectedMessage, dir)
			findings = append(findings, located(root, dir, message))
		}
	}
	return findings, nil
}

func missing(root string) (
	findings []finding.Finding,
	err error,
) {
	for _, dir := range treespec.Directories() {
		_, err := os.Stat(filepath.Join(root, filepath.FromSlash(dir)))
		if errors.Is(err, fs.ErrNotExist) {
			findings = append(findings, located(root, dir, fmt.Sprintf(missingMessage, dir)))
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("stat %s: %w", dir, err)
		}
	}
	return findings, nil
}

func packageDirs(
	root string,
	paths []string,
) (
	dirs []string,
	err error,
) {
	for _, path := range paths {
		relative, err := filepath.Rel(root, filepath.Dir(path))
		if err != nil {
			return nil, fmt.Errorf("relative %s: %w", path, err)
		}
		dirs = append(dirs, filepath.ToSlash(relative))
	}
	slices.Sort(dirs)
	return slices.Compact(dirs), nil
}

func isExcluded(dir string) bool {
	if slices.Contains(strings.Split(dir, "/"), testdataDir) {
		return true
	}
	return slices.ContainsFunc(treespec.Excluded(), func(excluded string) bool {
		return dir == excluded || strings.HasPrefix(dir, excluded+"/")
	})
}

func located(
	root string,
	dir string,
	message string,
) finding.Finding {
	return finding.Finding{
		Path:    filepath.Join(root, filepath.FromSlash(dir)),
		Line:    firstLine,
		Rule:    treeRule,
		Message: message,
	}
}
