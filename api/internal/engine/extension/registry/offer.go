package registry

import "github.com/char2cs/crowbar/api/internal/domain"

type Offer struct {
	ID       domain.ExtensionID
	Entry    Entry
	Provides []Interface
	Uses     []string
}
