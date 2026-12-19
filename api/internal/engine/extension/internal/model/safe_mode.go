package model

import "github.com/char2cs/crowbar/api/internal/domain"

type SafeMode struct {
	Active bool
	Blamed []domain.ExtensionID
}
