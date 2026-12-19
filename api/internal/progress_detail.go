package internal

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

type progressDetail struct {
	Phase string     `json:"phase"`
	Step  migrate.ID `json:"step"`
	Index int        `json:"index"`
	Total int        `json:"total"`
}
