package newthread

import "github.com/char2cs/crowbar/api/internal/domain"

type Contributors struct {
	Owner    domain.ExtensionID
	OwnerKey string
	Declared []domain.ExtensionID
}
