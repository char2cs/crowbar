package extui

import "github.com/char2cs/crowbar/api/internal/domain"

type Caller struct {
	Kind CallerKind
	Page domain.ExtensionID
}
