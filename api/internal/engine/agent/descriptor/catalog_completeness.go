package descriptor

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

type CatalogCompleteness = spec.CatalogCompleteness

const (
	CatalogCompletenessComplete     = spec.CatalogCompletenessComplete
	CatalogCompletenessModelVisible = spec.CatalogCompletenessModelVisible
	CatalogCompletenessPluginOnly   = spec.CatalogCompletenessPluginOnly
)
