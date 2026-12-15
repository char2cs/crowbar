package clock

import "time"

type wall struct {
	imports Imports
}

func (w wall) Now() time.Time {
	now := w.imports.Now()
	return time.Unix(int64(now.Seconds), int64(now.Nanoseconds)).UTC()
}

func (w wall) Sleep(pause time.Duration) {
	w.imports.Sleep(pause)
}
