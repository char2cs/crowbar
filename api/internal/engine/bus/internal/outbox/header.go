package outbox

import "time"

type Header struct {
	ID      string
	Name    string
	Created time.Time
}
