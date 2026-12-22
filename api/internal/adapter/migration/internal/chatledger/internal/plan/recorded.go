package plan

import (
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

type Recorded struct {
	Marked func(key string) (migratetally.Counts, bool)
	Noted  func(key string) (migratetally.Note, bool)
}
