package view

import "github.com/char2cs/crowbar/api/internal/engine/extension/registry"

type Catalogued interface {
	Catalogue() registry.Catalogue
}
