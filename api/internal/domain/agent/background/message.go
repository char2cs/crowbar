package background

import "time"

type Message struct {
	Author Author
	Text   string
	At     time.Time
}
