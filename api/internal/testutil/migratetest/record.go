package migratetest

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

type record struct {
	Kind   string         `json:"kind"`
	Step   int            `json:"step"`
	Key    string         `json:"key"`
	Detail string         `json:"detail"`
	Counts migrate.Counts `json:"counts"`
}
