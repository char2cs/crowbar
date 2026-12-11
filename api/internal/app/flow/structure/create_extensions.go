package structure

import "github.com/char2cs/crowbar/api/internal/engine/extension/registry"

type CreateExtensions interface {
	Catalogue() registry.Catalogue
}
