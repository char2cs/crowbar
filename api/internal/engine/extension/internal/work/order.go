package work

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Order struct {
	Owner   extension.ID
	Key     string
	Program *Program
	Web     *Web
	Limit   time.Duration
}
