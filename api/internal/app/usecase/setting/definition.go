package setting

import (
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

type Definition struct {
	Key     domainsetting.Key
	Type    domainsetting.Type
	Scope   domainsetting.Scope
	Default any
}
