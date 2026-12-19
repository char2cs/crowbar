package contribution

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/tool"
)

type Offer struct {
	ID        extension.ID
	Entry     Entry
	Provides  []Interface
	Uses      []string
	Tools     []tool.Source
	Templates map[string]grant.Template
	Emits     []Event
}
