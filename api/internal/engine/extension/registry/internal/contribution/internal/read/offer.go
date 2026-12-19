package read

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/interop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/set"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/tool"
)

type Offer struct {
	ID        domain.ExtensionID
	Entry     set.Entry
	Provides  []interop.Interface
	Uses      []string
	Tools     []tool.Source
	Templates map[string]grant.Template
	Emits     []interop.Event
}
