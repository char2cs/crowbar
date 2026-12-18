package document

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document/internal/action"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document/internal/command"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document/internal/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document/internal/page"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document/internal/setting"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document/internal/tool"
)

type Contributes struct {
	Folders         folder.Contribution   `yaml:"folders"`
	Decorations     []string              `yaml:"decorations"`
	Actions         []action.Declaration  `yaml:"actions"`
	Handlers        []string              `yaml:"handlers"`
	Slots           []string              `yaml:"slots"`
	Constraints     []string              `yaml:"constraints"`
	IDETabs         []page.IDETab         `yaml:"ide-tabs"`
	Views           []page.View           `yaml:"views"`
	Sidebars        []page.Sidebar        `yaml:"sidebars"`
	Modals          []page.Modal          `yaml:"modals"`
	Commands        []command.Declaration `yaml:"commands"`
	AttachmentTypes []page.AttachmentType `yaml:"attachment-types"`
	BlockRenderers  []page.BlockRenderer  `yaml:"block-renderers"`
	Settings        []setting.Declaration `yaml:"settings"`
	SettingsPage    string                `yaml:"settings-page"`
	Tools           []tool.Declaration    `yaml:"tools"`
}
