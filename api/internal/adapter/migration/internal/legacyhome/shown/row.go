package shown

import "time"

type row struct {
	id      string
	level   string
	order   int
	kind    int
	created time.Time
	rank    func(int)
}
