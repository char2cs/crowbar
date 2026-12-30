package document

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/action"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/flow"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/page"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/setting"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/shortcut"
)

type Contributes struct {
	Folders         folder.Contribution    `yaml:"folders"`
	Decorations     []string               `yaml:"decorations"`
	Actions         []action.Declaration   `yaml:"actions"`
	Handlers        []string               `yaml:"handlers"`
	Slots           []string               `yaml:"slots"`
	Constraints     []string               `yaml:"constraints"`
	IDETabs         []page.IDETab          `yaml:"ide-tabs"`
	Views           []page.View            `yaml:"views"`
	Sidebars        []page.Sidebar         `yaml:"sidebars"`
	Modals          []page.Modal           `yaml:"modals"`
	Commands        []action.Command       `yaml:"commands"`
	AttachmentTypes []page.AttachmentType  `yaml:"attachment-types"`
	BlockRenderers  []page.BlockRenderer   `yaml:"block-renderers"`
	Settings        []setting.Declaration  `yaml:"settings"`
	SettingsPage    string                 `yaml:"settings-page"`
	Tools           []action.Tool          `yaml:"tools"`
	Flows           []flow.Declaration     `yaml:"flows"`
	Shortcuts       []shortcut.Declaration `yaml:"shortcuts"`
}
