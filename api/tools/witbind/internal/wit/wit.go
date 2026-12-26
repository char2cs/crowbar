package wit

import (
	"fmt"
	"io/fs"
	"path"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/contract"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/ident"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/order"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/resolve"
)

const (
	witLoadFailure    = "load wit %s: %w"
	witDepsFailure    = "load wit deps of %s: %w"
	witContractFailed = "load wit contract %s: %w"
)

func Load(
	fsys fs.FS,
	dir string,
) (
	*contract.Contract,
	error,
) {
	root, err := readWitPackage(fsys, dir)
	if err != nil {
		return nil, fmt.Errorf(witLoadFailure, dir, err)
	}
	deps, err := readWitDeps(fsys, path.Join(dir, ident.DepsDirectory))
	if err != nil {
		return nil, fmt.Errorf(witDepsFailure, dir, err)
	}
	loaded, err := contract.New(root, deps)
	if err != nil {
		return nil, fmt.Errorf(witContractFailed, dir, err)
	}
	if err = resolve.Resolve(loaded); err != nil {
		return nil, fmt.Errorf(witContractFailed, dir, err)
	}
	if err = order.Order(loaded); err != nil {
		return nil, fmt.Errorf(witContractFailed, dir, err)
	}
	return loaded, nil
}
