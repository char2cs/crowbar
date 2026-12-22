package surface

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/catalog"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/prompt"
)

type PresentationSpec struct {
	PromptSubmit *prompt.SubmitSpec        `yaml:"prompt_submit"`
	SlashCatalog *catalog.SlashCatalogSpec `yaml:"slash_catalog"`
}
