package document

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document/internal/interop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document/internal/permission"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document/internal/runtime"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document/internal/trigger"
)

type Manifest struct {
	Manifest       int                     `yaml:"manifest"`
	ID             string                  `yaml:"id"`
	Name           string                  `yaml:"name"`
	Version        string                  `yaml:"version"`
	Author         string                  `yaml:"author"`
	Description    string                  `yaml:"description"`
	World          string                  `yaml:"world"`
	Wasm           string                  `yaml:"wasm"`
	UI             string                  `yaml:"ui"`
	Files          map[string]string       `yaml:"files"`
	StorageVersion int                     `yaml:"storage-version"`
	Limits         runtime.Limits          `yaml:"limits"`
	Grants         permission.Grants       `yaml:"grants"`
	Contributes    Contributes             `yaml:"contributes"`
	Events         trigger.Events          `yaml:"events"`
	Schedule       []trigger.ScheduleEntry `yaml:"schedule"`
	Provides       []string                `yaml:"provides"`
	Uses           []interop.Use           `yaml:"uses"`
}
