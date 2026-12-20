package settingdeclaration

import (
	"slices"

	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

func Find(
	decls []Declaration,
	key domainsetting.Key,
) (
	found Declaration,
	ok bool,
) {
	index := slices.IndexFunc(decls, func(candidate Declaration) bool {
		return candidate.Key == key
	})
	if index < 0 {
		return Declaration{}, false
	}
	return decls[index], true
}
