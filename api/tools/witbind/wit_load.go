package witbind

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
)

const (
	witNoFiles        = "no wit files in %s"
	witPackageClash   = "files declare different packages"
	witLoadFailure    = "load wit %s: %w"
	witDepsFailure    = "load wit deps of %s: %w"
	witContractFailed = "load wit contract %s: %w"
)

func LoadWit(
	fsys fs.FS,
	dir string,
) (
	*WitContract,
	error,
) {
	root, err := readWitPackage(fsys, dir)
	if err != nil {
		return nil, fmt.Errorf(witLoadFailure, dir, err)
	}
	deps, err := readWitDeps(fsys, path.Join(dir, witDepsDirectory))
	if err != nil {
		return nil, fmt.Errorf(witDepsFailure, dir, err)
	}
	contract, err := newWitContract(root, deps)
	if err != nil {
		return nil, fmt.Errorf(witContractFailed, dir, err)
	}
	if err = resolveWit(contract); err != nil {
		return nil, fmt.Errorf(witContractFailed, dir, err)
	}
	if err = orderWit(contract); err != nil {
		return nil, fmt.Errorf(witContractFailed, dir, err)
	}
	return contract, nil
}

func readWitDeps(
	fsys fs.FS,
	dir string,
) (
	deps []*WitPackage,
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
		var dep *WitPackage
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
	merged *WitPackage,
	err error,
) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), witFileSuffix) {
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
	merged *WitPackage,
) (
	*WitPackage,
	error,
) {
	data, err := fs.ReadFile(fsys, file)
	if err != nil {
		return nil, err
	}
	parsed, err := parseWitFile(file, string(data))
	if err != nil {
		return nil, err
	}
	if merged == nil {
		return parsed, nil
	}
	if merged.ID != parsed.ID {
		return nil, &WitResolveError{Subject: file, Reason: witPackageClash}
	}
	mergeWitPackage(merged, parsed)
	return merged, nil
}

func mergeWitPackage(
	target *WitPackage,
	source *WitPackage,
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
