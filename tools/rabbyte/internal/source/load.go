package source

import (
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	vendorDir     = "vendor"
	testdataDir   = "testdata"
	generatedStem = "_gen.go"
	hiddenPrefix  = "."
)

func Load(roots []string) (
	packages []*Package,
	err error,
) {
	dirs := make(map[string][]string)
	for _, root := range roots {
		err = filepath.WalkDir(root, collector(root, dirs))
		if err != nil {
			return nil, fmt.Errorf("walk %s: %w", root, err)
		}
	}
	for _, dir := range slices.Sorted(maps.Keys(dirs)) {
		pkg, err := loadDir(dir, dirs[dir])
		if err != nil {
			return nil, err
		}
		packages = appendNonEmpty(packages, pkg)
	}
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

func collector(
	root string,
	dirs map[string][]string,
) fs.WalkDirFunc {
	return func(
		path string,
		entry fs.DirEntry,
		err error,
	) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return visitDir(root, path, entry)
		}
		if strings.HasSuffix(path, goSuffix) && !strings.HasSuffix(path, generatedStem) {
			dir := filepath.Dir(path)
			dirs[dir] = append(dirs[dir], path)
		}
		return nil
	}
}

func visitDir(
	root string,
	path string,
	entry fs.DirEntry,
) error {
	name := entry.Name()
	skipped := name == vendorDir || name == testdataDir
	hidden := path != root && strings.HasPrefix(name, hiddenPrefix)
	if skipped || hidden {
		return fs.SkipDir
	}
	return nil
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
	return NewPackage(dir, files), nil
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
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	if IsGenerated(src) {
		return nil, nil
	}
	return Parse(path, src)
}
