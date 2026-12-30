package entry

import "time"

type Decision struct {
	Client   string
	At       time.Time
	Reviewed string `json:"-"`
}
