package internal

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/adapter"
	adapterextension "github.com/char2cs/crowbar/api/internal/adapter/extension"
	"github.com/char2cs/crowbar/api/internal/app/flow/toolset"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func openRegistry(
	_ env,
	in layers,
) (
	out layers,
	shut closer,
	err error,
) {
	db := in.adapters.Store(adapter.Extension)
	records, err := adapterextension.NewDocuments(db, "registry_records", func(r registry.Record) extension.ID { return r.ID })
	if err != nil {
		return layers{}, nil, fmt.Errorf("records: %w", err)
	}
	grants, err := adapterextension.NewDocuments(db, "registry_books", func(b registry.Book) extension.ID { return b.Extension })
	if err != nil {
		return layers{}, nil, fmt.Errorf("grants: %w", err)
	}
	in.registry = registry.New(records, grants, in.bus)
	return in, nil, nil
}

func openToolset(
	_ env,
	in layers,
) (
	out layers,
	shut closer,
	err error,
) {
	in.toolset = toolset.New(registry.NewToolServers(in.registry))
	return in, nil, nil
}
