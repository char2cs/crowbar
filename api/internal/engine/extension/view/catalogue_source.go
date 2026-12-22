package view

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension/catalogue"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type catalogueSource struct {
	registry *registry.Registry
}

func NewCatalogueSource(
	held *registry.Registry,
) interface {
	Catalogue() catalogue.View
} {
	return &catalogueSource{registry: held}
}

func (s *catalogueSource) Catalogue() (
	view catalogue.View,
) {
	held := s.registry.Catalogue()
	view = catalogue.View{Revision: held.Revision, Interfaces: make([]catalogue.InterfaceView, 0, len(held.Interfaces))}
	for _, provision := range held.Interfaces {
		view.Interfaces = append(view.Interfaces, interfaceView(provision))
	}
	return view
}

func interfaceView(
	provision registry.Provision,
) (
	view catalogue.InterfaceView,
) {
	view = catalogue.InterfaceView{
		Interface: provision.Interface,
		Version:   provision.Version,
		Provider:  provision.Provider.String(),
		Available: provision.Available,
		Functions: make([]string, 0, len(provision.Functions)),
		Events:    make([]catalogue.EventView, 0, len(provision.Events)),
	}
	for _, function := range provision.Functions {
		view.Functions = append(view.Functions, function.Name)
	}
	for _, event := range provision.Events {
		view.Events = append(view.Events, catalogue.EventView{Name: event.Name, Schema: event.Schema})
	}
	return view
}
