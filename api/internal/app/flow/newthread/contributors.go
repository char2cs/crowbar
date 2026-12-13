package newthread

import "github.com/char2cs/crowbar/api/internal/domain"

type Contributors struct {
	Owner    domain.ExtensionID
	Declared []domain.ExtensionID
}
