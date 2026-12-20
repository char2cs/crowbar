package gen

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/codec"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/collect"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/entry"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/gotype"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/host"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/layout"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/spec"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/write"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

func genGeneratedFiles(
	pkg string,
	scope *collect.Scope,
	geometry *layout.Layout,
	entries []*entry.Entry,
) (
	files []spec.File,
	err error,
) {
	coder, err := genAssemble(genCodecFile, pkg, codec.EmitCodecs(geometry, entries))
	if err != nil {
		return nil, err
	}
	var impls []*model.Interface
	for _, iface := range scope.Imports {
		if host.HasImpl(iface) {
			impls = append(impls, iface)
		}
	}
	world, err := genAssemble(genWorldFile, pkg, genEmitWorld(scope, impls))
	if err != nil {
		return nil, err
	}
	files = append(files, coder, world)
	interfaces, err := genInterfaceFiles(pkg, scope, geometry)
	if err != nil {
		return nil, err
	}
	return append(files, interfaces...), nil
}

func genInterfaceFiles(
	pkg string,
	scope *collect.Scope,
	geometry *layout.Layout,
) (
	files []spec.File,
	err error,
) {
	seen := make(map[string]bool)
	for _, iface := range scope.All() {
		name := gotype.Snake(iface.Name) + genGoSuffix
		if seen[name] {
			return nil, &spec.Error{Subject: iface.ID, Reason: fmt.Sprintf(genDuplicateFile, name)}
		}
		seen[name] = true
		file, assembleErr := genAssemble(name, pkg, genInterfaceSource(scope, geometry, iface))
		if assembleErr != nil {
			return nil, assembleErr
		}
		files = append(files, file)
	}
	return files, nil
}

func genInterfaceSource(
	scope *collect.Scope,
	geometry *layout.Layout,
	iface *model.Interface,
) string {
	var w write.Emitter
	if slices.Contains(scope.Exports, iface) {
		host.EmitExported(&w, geometry, iface)
		return w.String()
	}
	host.EmitImported(&w, geometry, iface)
	return w.String()
}
