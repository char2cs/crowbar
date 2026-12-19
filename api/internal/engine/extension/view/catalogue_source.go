package view

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type catalogueSource struct {
	registry *registry.Registry
}

func NewCatalogueSource(
	held *registry.Registry,
) interface {
	Catalogue() domain.CatalogueView
} {
	return &catalogueSource{registry: held}
}

func (s *catalogueSource) Catalogue() (
	view domain.CatalogueView,
) {
	held := s.registry.Catalogue()
	view = domain.CatalogueView{Revision: held.Revision, Interfaces: make([]domain.CatalogueInterfaceView, 0, len(held.Interfaces))}
	for _, provision := range held.Interfaces {
		view.Interfaces = append(view.Interfaces, interfaceView(provision))
	}
	return view
}

func interfaceView(
	provision registry.Provision,
) (
	view domain.CatalogueInterfaceView,
) {
	view = domain.CatalogueInterfaceView{
		Interface: provision.Interface,
		Version:   provision.Version,
		Provider:  provision.Provider.String(),
		Available: provision.Available,
		Functions: make([]string, 0, len(provision.Functions)),
		Events:    make([]domain.CatalogueEventView, 0, len(provision.Events)),
	}
	for _, function := range provision.Functions {
		view.Functions = append(view.Functions, function.Name)
	}
	for _, event := range provision.Events {
		view.Events = append(view.Events, domain.CatalogueEventView{Name: event.Name, Schema: event.Schema})
	}
	return view
}
