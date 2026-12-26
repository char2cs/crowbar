package wit

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/contract"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/fault"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/ident"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/parse"
)

const (
	witNoFiles      = "no wit files in %s"
	witPackageClash = "files declare different packages"
)

func readWitDeps(
	fsys fs.FS,
	dir string,
) (
	deps []*contract.Package,
	err error,
) {
	entries, err := fs.ReadDir(fsys, dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	for _, item := range entries {
		if !item.IsDir() {
			continue
		}
		var dep *contract.Package
		if dep, err = readWitPackage(fsys, path.Join(dir, item.Name())); err != nil {
			return nil, err
		}
		deps = append(deps, dep)
	}
	return deps, nil
}

func readWitPackage(
	fsys fs.FS,
	dir string,
) (
	merged *contract.Package,
	err error,
) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, err
	}
	for _, item := range entries {
		if item.IsDir() || !strings.HasSuffix(item.Name(), ident.FileSuffix) {
			continue
		}
		if merged, err = readWitFile(fsys, path.Join(dir, item.Name()), merged); err != nil {
			return nil, err
		}
	}
	if merged == nil {
		return nil, fmt.Errorf(witNoFiles, dir)
	}
	return merged, nil
}

func readWitFile(
	fsys fs.FS,
	file string,
	merged *contract.Package,
) (
	*contract.Package,
	error,
) {
	data, err := fs.ReadFile(fsys, file)
	if err != nil {
		return nil, err
	}
	parsed, err := parse.Parse(file, string(data))
	if err != nil {
		return nil, err
	}
	if merged == nil {
		return parsed, nil
	}
	if merged.ID != parsed.ID {
		return nil, &fault.ResolveError{Subject: file, Reason: witPackageClash}
	}
	mergeWitPackage(merged, parsed)
	return merged, nil
}

func mergeWitPackage(
	target *contract.Package,
	source *contract.Package,
) {
	target.Interfaces = append(target.Interfaces, source.Interfaces...)
	target.Worlds = append(target.Worlds, source.Worlds...)
}
