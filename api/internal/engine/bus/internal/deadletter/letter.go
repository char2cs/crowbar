package deadletter

import "time"

type Letter struct {
	Subscriber string
	Target     string
	Source     string
	Seq        int64
	Name       string
	Payload    []byte
	Reason     string
	Attempts   int
	Created    time.Time
}
