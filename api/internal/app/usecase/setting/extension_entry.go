package setting

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type ExtensionEntry struct {
	Extension domain.ExtensionID
	Setting   registry.Setting
	Value     domainsetting.Value
}
