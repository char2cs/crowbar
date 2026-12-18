package local

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Entry struct {
	Path    string
	Kind    Kind
	ID      domain.ExtensionID
	Release registry.Release
	Invalid error
}
