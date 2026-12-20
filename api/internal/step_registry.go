package internal

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/internal/stack"

	"github.com/char2cs/crowbar/api/internal/adapter"
	adapterextension "github.com/char2cs/crowbar/api/internal/adapter/extension"
	"github.com/char2cs/crowbar/api/internal/app/flow/toolset"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func openRegistry(
	_ stack.Env,
	in stack.Layers,
) (
	out stack.Layers,
	shut stack.Closer,
	err error,
) {
	db := in.Adapters.Store(adapter.Extension)
	records, err := adapterextension.NewDocuments(db, "registry_records", func(r registry.Record) extension.ID { return r.ID })
	if err != nil {
		return stack.Layers{}, nil, fmt.Errorf("records: %w", err)
	}
	grants, err := adapterextension.NewDocuments(db, "registry_books", func(b registry.Book) extension.ID { return b.Extension })
	if err != nil {
		return stack.Layers{}, nil, fmt.Errorf("grants: %w", err)
	}
	in.Registry = registry.New(records, grants, in.Bus)
	return in, nil, nil
}

func openToolset(
	_ stack.Env,
	in stack.Layers,
) (
	out stack.Layers,
	shut stack.Closer,
	err error,
) {
	in.Toolset = toolset.New(registry.NewToolServers(in.Registry))
	return in, nil, nil
}
