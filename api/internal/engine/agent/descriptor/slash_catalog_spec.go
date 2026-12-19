package descriptor

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

type SlashCatalogSpec = spec.SlashCatalogSpec

const (
	DefaultCatalogTimeoutMS         = spec.DefaultCatalogTimeoutMS
	DefaultCatalogMaxStdoutBytes    = spec.DefaultCatalogMaxStdoutBytes
	DefaultCatalogMaxStderrBytes    = spec.DefaultCatalogMaxStderrBytes
	DefaultCatalogMaxItems          = spec.DefaultCatalogMaxItems
	DefaultCatalogDetailConcurrency = spec.DefaultCatalogDetailConcurrency
	MaxCatalogTimeoutMS             = spec.MaxCatalogTimeoutMS
	MaxCatalogStdoutBytes           = spec.MaxCatalogStdoutBytes
	MaxCatalogStderrBytes           = spec.MaxCatalogStderrBytes
	MaxCatalogItems                 = spec.MaxCatalogItems
	MaxCatalogDetailConcurrency     = spec.MaxCatalogDetailConcurrency
)
