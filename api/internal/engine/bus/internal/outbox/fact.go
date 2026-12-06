package outbox

import "time"

type Fact struct {
	Source  string
	Seq     int64
	ID      string
	Name    string
	Payload []byte
	Created time.Time
}
