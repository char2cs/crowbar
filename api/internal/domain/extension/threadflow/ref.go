package threadflow

import "github.com/char2cs/crowbar/api/internal/domain/extension"

type Ref struct {
	Extension extension.ID `json:"extension"`
	ID        ID           `json:"id"`
}
