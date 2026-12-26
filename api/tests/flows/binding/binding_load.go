package binding

import (
	"fmt"
	"io/fs"
	"path"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
)

const tableGlob = "*.yaml"

func Load(
	fsys fs.FS,
) (
	binding *Binding,
	err error,
) {
	tables := map[daemon.APIVersion]Table{}
	for _, version := range []daemon.APIVersion{daemon.V0, daemon.V1} {
		tables[version], err = loadVersion(fsys, string(version))
		if err != nil {
			return nil, fmt.Errorf("load binding: %w", err)
		}
	}
	return New(tables), nil
}

func loadVersion(
	fsys fs.FS,
	dir string,
) (
	merged Table,
	err error,
) {
	merged = Table{}
	files, err := fs.Glob(fsys, path.Join(dir, tableGlob))
	if err != nil {
		return nil, fmt.Errorf("list %s: %w", dir, err)
	}
	for _, file := range files {
		if err = mergeFile(fsys, file, merged); err != nil {
			return nil, err
		}
	}
	return merged, nil
}

func mergeFile(
	fsys fs.FS,
	file string,
	into Table,
) error {
	source, err := fs.ReadFile(fsys, file)
	if err != nil {
		return fmt.Errorf("read %s: %w", file, err)
	}
	table, err := ParseTable(source)
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	for action, route := range table {
		if _, taken := into[action]; taken {
			return fmt.Errorf("%s: action %q: %w", file, action, ErrDuplicateAction)
		}
		into[action] = route
	}
	return nil
}
