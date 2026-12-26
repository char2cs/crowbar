package migratetest

import (
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

type record struct {
	Kind   string              `json:"kind"`
	Step   int                 `json:"step"`
	Key    string              `json:"key"`
	Detail string              `json:"detail"`
	Counts migratetally.Counts `json:"counts"`
}
