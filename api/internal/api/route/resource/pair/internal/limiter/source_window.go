package limiter

import "time"

type sourceWindow struct {
	count int
	ends  time.Time
}
