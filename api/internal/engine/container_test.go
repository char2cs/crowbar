package engine_test

import (
	"go/build"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	enginePrefix = "github.com/char2cs/crowbar/api/internal/engine/"
	adapterRoot  = "github.com/char2cs/crowbar/api/internal/adapter"
)

func TestEngines_DoNotCrossImport(t *testing.T) {
	root, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}

	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}

	var checked int
	for _, e := range entries {
		if e.IsDir() {
			checked += reportCrossImports(t, root, e.Name())
		}
	}

	if checked == 0 {
		t.Fatal("the walk found no engine packages; this guard is not actually checking anything")
	}
}

func reportCrossImports(
	t *testing.T,
	root string,
	engine string,
) (checked int) {
	t.Helper()
	packages := goPackages(t, filepath.Join(root, engine))
	for dir, pkg := range packages {
		rel, _ := filepath.Rel(root, dir)
		for _, imp := range crossImports(pkg, enginePrefix+engine) {
			t.Errorf(
				"engine/%s imports %s — engines must not cross-import; promote the shared capability to core/",
				rel, imp,
			)
		}
	}
	return len(packages)
}

func crossImports(
	pkg *build.Package,
	own string,
) (crossed []string) {
	imports := append(append([]string{}, pkg.Imports...), pkg.TestImports...)
	for _, imp := range imports {
		foreignEngine := strings.HasPrefix(imp, enginePrefix) && imp != own && !strings.HasPrefix(imp, own+"/")
		if foreignEngine {
			crossed = append(crossed, imp)
		}
	}
	return crossed
}

func TestEngines_DoNotImportAnyAdapter(t *testing.T) {
	root, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}

	for dir, pkg := range goPackages(t, root) {
		rel, _ := filepath.Rel(root, dir)
		for _, imp := range adapterImports(pkg) {
			t.Errorf("engine/%s imports %s — the engine declares the port, the adapter supplies the instance",
				rel, imp)
		}
	}
}

func adapterImports(pkg *build.Package) (adapters []string) {
	for _, imp := range pkg.Imports {
		if imp == adapterRoot || strings.HasPrefix(imp, adapterRoot+"/") {
			adapters = append(adapters, imp)
		}
	}
	return adapters
}

func goPackages(
	t *testing.T,
	root string,
) (packages map[string]*build.Package) {
	t.Helper()
	packages = make(map[string]*build.Package)
	err := filepath.WalkDir(root, func(
		path string,
		entry os.DirEntry,
		err error,
	) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			return nil
		}
		if pkg, importErr := build.ImportDir(path, 0); importErr == nil {
			packages[path] = pkg
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return packages
}
