package schedule

import "time"

type Entry struct {
	ID    string
	Every time.Duration
}
