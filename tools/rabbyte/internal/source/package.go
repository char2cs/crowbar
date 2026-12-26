package source

import (
	"strings"
)

type Package struct {
	Dir        string
	Name       string
	ImportPath string
	Module     map[string]*Package
	Files      []*File
}

func NewPackage(
	dir string,
	files []*File,
) *Package {
	return &Package{Dir: dir, Name: nameOf(files), Files: files}
}

func nameOf(files []*File) string {
	for _, file := range files {
		if !file.IsTest() {
			return file.AST.Name.Name
		}
	}
	if len(files) == 0 {
		return ""
	}
	return strings.TrimSuffix(files[0].AST.Name.Name, "_test")
}

func (pkg *Package) Stems() (stems map[string]bool) {
	stems = make(map[string]bool, len(pkg.Files))
	for _, file := range pkg.Files {
		stems[file.Stem()] = true
	}
	return stems
}

func Index(packages []*Package) {
	module := make(map[string]*Package, len(packages))
	for _, pkg := range packages {
		module[pkg.ImportPath] = pkg
	}
	for _, pkg := range packages {
		pkg.Module = module
	}
}
