package model

import "time"

type Entry struct {
	ID    string
	Every time.Duration
	While string
}
