package extui

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Caller struct {
	Kind CallerKind
	Page extension.ID
}
