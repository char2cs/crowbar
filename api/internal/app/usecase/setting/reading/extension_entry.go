package reading

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type ExtensionEntry struct {
	Extension extension.ID
	Setting   registry.Setting
	Value     domainsetting.Value
}
