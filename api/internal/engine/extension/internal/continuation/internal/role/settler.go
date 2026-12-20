package role

import "github.com/char2cs/crowbar/api/internal/domain/extension"

type Settler interface {
	Complete(owner extension.ID, id string, value []byte) error
	Fail(owner extension.ID, id, reason string) error
}
