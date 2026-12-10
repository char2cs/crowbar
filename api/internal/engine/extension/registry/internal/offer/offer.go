package offer

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/tool"
)

type Offer struct {
	ID        domain.ExtensionID
	Entry     contribution.Entry
	Provides  []Interface
	Uses      []string
	Tools     []tool.Source
	Templates map[string]grant.Template
	Emits     []Event
}
