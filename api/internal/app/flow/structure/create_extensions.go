package structure

import "github.com/char2cs/crowbar/api/internal/domain"

type CreateExtensions interface {
	On(id domain.ExtensionID) bool
}
