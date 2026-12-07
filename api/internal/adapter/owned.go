package adapter

import (
	gormdb "gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
)

type owned struct {
	db     *gormdb.DB
	outbox *outbox.Outbox
}
