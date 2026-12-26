package health

import "github.com/char2cs/crowbar/api/internal/domain/extension"

type SafeMode struct {
	Active bool
	Blamed []extension.ID
}
