package agent

import "time"

type deadlineSetter interface {
	SetWriteDeadline(t time.Time) error
}
