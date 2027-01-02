package work

import "time"

type Earlier struct {
	Steps int64     `json:"steps"`
	Since time.Time `json:"since"`
}
