package load

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"

	contractpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/contract"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/lex"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/model"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/order"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/parse"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/resolve"
)

const (
	witNoFiles        = "no wit files in %s"
	witPackageClash   = "files declare different packages"
	witLoadFailure    = "load wit %s: %w"
	witDepsFailure    = "load wit deps of %s: %w"
	witContractFailed = "load wit contract %s: %w"
)

func Load(
	fsys fs.FS,
	dir string,
) (
	*contractpkg.Contract,
	error,
) {
	root, err := readWitPackage(fsys, dir)
	if err != nil {
		return nil, fmt.Errorf(witLoadFailure, dir, err)
	}
	deps, err := readWitDeps(fsys, path.Join(dir, lex.DepsDirectory))
	if err != nil {
		return nil, fmt.Errorf(witDepsFailure, dir, err)
	}
	contract, err := contractpkg.New(root, deps)
	if err != nil {
		return nil, fmt.Errorf(witContractFailed, dir, err)
	}
	if err = resolve.Resolve(contract); err != nil {
		return nil, fmt.Errorf(witContractFailed, dir, err)
	}
	if err = order.Order(contract); err != nil {
		return nil, fmt.Errorf(witContractFailed, dir, err)
	}
	return contract, nil
}

func readWitDeps(
	fsys fs.FS,
	dir string,
) (
	deps []*model.Package,
	err error,
) {
	entries, err := fs.ReadDir(fsys, dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		var dep *model.Package
		if dep, err = readWitPackage(fsys, path.Join(dir, entry.Name())); err != nil {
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
	merged *model.Package,
	err error,
) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), lex.FileSuffix) {
			continue
		}
		if merged, err = readWitFile(fsys, path.Join(dir, entry.Name()), merged); err != nil {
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
	merged *model.Package,
) (
	*model.Package,
	error,
) {
	data, err := fs.ReadFile(fsys, file)
	if err != nil {
		return nil, err
	}
	parsed, err := parse.File(file, string(data))
	if err != nil {
		return nil, err
	}
	if merged == nil {
		return parsed, nil
	}
	if merged.ID != parsed.ID {
		return nil, &contractpkg.ResolveError{Subject: file, Reason: witPackageClash}
	}
	mergeWitPackage(merged, parsed)
	return merged, nil
}

func mergeWitPackage(
	target *model.Package,
	source *model.Package,
) {
	for _, iface := range source.Interfaces {
		iface.Package = target
	}
	for _, world := range source.Worlds {
		world.Package = target
	}
	target.Interfaces = append(target.Interfaces, source.Interfaces...)
	target.Worlds = append(target.Worlds, source.Worlds...)
}
