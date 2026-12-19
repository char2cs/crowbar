package journal

import "time"

type LogFact struct {
	Source  string
	Seq     int64
	ID      string
	Name    string
	Payload []byte
	Created time.Time
}
