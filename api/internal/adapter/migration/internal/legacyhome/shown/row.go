package shown

import (
	"cmp"
	"time"
)

type row struct {
	id      string
	level   string
	order   int
	kind    int
	created time.Time
	after   tail
	rank    func(int)
}

type tail struct {
	order int
	kind  int
	id    string
}

func compareRows(
	a row,
	b row,
) int {
	return cmp.Or(
		cmp.Compare(a.level, b.level),
		cmp.Compare(a.order, b.order),
		cmp.Compare(a.kind, b.kind),
		a.created.Compare(b.created),
		cmp.Compare(a.id, b.id),
		cmp.Compare(min(len(a.after.id), 1), min(len(b.after.id), 1)),
		cmp.Compare(a.after.order, b.after.order),
		cmp.Compare(a.after.kind, b.after.kind),
		cmp.Compare(a.after.id, b.after.id),
	)
}
