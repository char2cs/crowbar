package source

import "github.com/char2cs/crowbar/api/internal/domain"

type Installed interface {
	Installed() []domain.ExtensionID
}
