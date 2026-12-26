package shown

import "time"

type row struct {
	id         string
	level      string
	order      int
	kind       int
	created    time.Time
	afterOrder int
	afterKind  int
	afterID    string
	rank       func(int)
}
