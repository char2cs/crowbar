package source

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/walk"
)

func Load(roots []string) (
	packages []*Package,
	err error,
) {
	paths, err := walk.GoFiles(roots)
	if err != nil {
		return nil, err
	}
	dirs := make(map[string][]string)
	for _, path := range paths {
		dir := filepath.Dir(path)
		dirs[dir] = append(dirs[dir], path)
	}
	for _, dir := range slices.Sorted(maps.Keys(dirs)) {
		pkg, err := loadDir(dir, dirs[dir])
		if err != nil {
			return nil, err
		}
		packages = appendNonEmpty(packages, pkg)
	}
	Index(packages)
	return packages, nil
}

func appendNonEmpty(
	packages []*Package,
	pkg *Package,
) []*Package {
	if len(pkg.Files) == 0 {
		return packages
	}
	return append(packages, pkg)
}

func loadDir(
	dir string,
	paths []string,
) (
	pkg *Package,
	err error,
) {
	var files []*File
	for _, path := range paths {
		file, err := loadFile(path)
		if err != nil {
			return nil, err
		}
		files = appendNonNil(files, file)
	}
	pkg = NewPackage(dir, files)
	pkg.ImportPath = importPath(dir)
	return pkg, nil
}

func appendNonNil(
	files []*File,
	file *File,
) []*File {
	if file == nil {
		return files
	}
	return append(files, file)
}

func loadFile(path string) (
	file *File,
	err error,
) {
	src, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	if IsGenerated(src) {
		return nil, nil
	}
	return Parse(path, src)
}
