package internal

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/adapter"
	adapterextension "github.com/char2cs/crowbar/api/internal/adapter/extension"
	"github.com/char2cs/crowbar/api/internal/app/flow/toolset"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func (b *builder) openRegistry(
	context.Context,
) error {
	db := b.adapters.Store(adapter.Extension)
	records, err := adapterextension.NewDocuments(db, "registry_records", func(r registry.Record) domain.ExtensionID { return r.ID })
	if err != nil {
		return fmt.Errorf("records: %w", err)
	}
	grants, err := adapterextension.NewDocuments(db, "registry_books", func(b registry.Book) domain.ExtensionID { return b.Extension })
	if err != nil {
		return fmt.Errorf("grants: %w", err)
	}
	b.registry = registry.New(records, grants, b.bus)
	return nil
}

func (b *builder) openToolset(
	context.Context,
) error {
	b.toolset = toolset.New(registry.NewToolServers(b.registry))
	return nil
}
