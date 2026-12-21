package document

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/declaration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/invocation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/page"
)

type Contributes struct {
	Folders         folder.Contribution      `yaml:"folders"`
	Decorations     []string                 `yaml:"decorations"`
	Actions         []invocation.Declaration `yaml:"actions"`
	Handlers        []string                 `yaml:"handlers"`
	Slots           []string                 `yaml:"slots"`
	Constraints     []string                 `yaml:"constraints"`
	IDETabs         []page.IDETab            `yaml:"ide-tabs"`
	Views           []page.View              `yaml:"views"`
	Sidebars        []page.Sidebar           `yaml:"sidebars"`
	Modals          []page.Modal             `yaml:"modals"`
	Commands        []declaration.Command    `yaml:"commands"`
	AttachmentTypes []page.AttachmentType    `yaml:"attachment-types"`
	BlockRenderers  []page.BlockRenderer     `yaml:"block-renderers"`
	Settings        []declaration.Setting    `yaml:"settings"`
	SettingsPage    string                   `yaml:"settings-page"`
	Tools           []declaration.Tool       `yaml:"tools"`
}
