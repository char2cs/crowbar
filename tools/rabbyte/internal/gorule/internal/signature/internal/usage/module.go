package usage

import (
	"errors"
	"fmt"
	"go/types"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gomod"
)

const (
	moduleFile = "go.mod"
	buildTags  = "-tags=noEmbed"
	everything = "./..."
)

type module struct {
	dir  string
	path string
}

func modulesOf(paths []string) (
	modules []module,
	err error,
) {
	for _, path := range paths {
		modules, err = withModuleOf(modules, path)
		if err != nil {
			return nil, err
		}
	}
	return modules, nil
}

func withModuleOf(
	modules []module,
	path string,
) (
	extended []module,
	err error,
) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve %s: %w", path, err)
	}
	dir, found, err := moduleDir(filepath.Dir(absolute))
	if err != nil {
		return nil, err
	}
	known := slices.ContainsFunc(modules, func(one module) bool { return one.dir == dir })
	if !found || known {
		return modules, nil
	}
	name, err := gomod.Module(dir)
	if err != nil {
		return nil, fmt.Errorf("read module: %w", err)
	}
	return append(modules, module{dir: dir, path: name}), nil
}

func moduleDir(start string) (
	dir string,
	found bool,
	err error,
) {
	for dir = start; ; dir = filepath.Dir(dir) {
		_, err = os.Stat(filepath.Join(dir, moduleFile))
		if err == nil {
			return dir, true, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return "", false, fmt.Errorf("stat %s: %w", dir, err)
		}
		if filepath.Dir(dir) == dir {
			return "", false, nil
		}
	}
}

func (owner module) load() (
	loaded []*packages.Package,
	err error,
) {
	config := &packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles |
			packages.NeedImports | packages.NeedTypes | packages.NeedTypesInfo | packages.NeedSyntax,
		Dir:        owner.dir,
		Tests:      true,
		BuildFlags: []string{buildTags},
	}
	loaded, err = packages.Load(config, everything)
	if err != nil {
		return nil, fmt.Errorf("go list: %w", err)
	}
	return slices.DeleteFunc(loaded, func(pkg *packages.Package) bool { return pkg.IllTyped }), nil
}

func (owner module) foreign(pkg *types.Package) bool {
	if pkg == nil {
		return false
	}
	inside := pkg.Path() == owner.path || strings.HasPrefix(pkg.Path(), owner.path+"/")
	return !inside
}
