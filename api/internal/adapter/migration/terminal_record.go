package migration

import "time"

type TerminalRecord struct {
	ID           string
	ThreadID     string
	SpaceID      string
	CWD          string
	Shell        string
	ProfileID    string
	CreatedAt    time.Time
	LastActiveAt time.Time
}
