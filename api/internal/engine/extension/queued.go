package extension

import "github.com/char2cs/crowbar/api/internal/domain"

type Queued struct {
	ID      domain.ExtensionID
	Version string
}
