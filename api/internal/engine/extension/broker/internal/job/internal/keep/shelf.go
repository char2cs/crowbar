package keep

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/work"
)

type Shelf interface {
	Open(owner extension.ID, key string) (kept Kept, err error)
	Read(
		owner extension.ID,
		key string,
		which work.Which,
		offset int64,
		length int,
	) (data []byte, total int64, err error)
	Forget(owner extension.ID, key string) (err error)
}
