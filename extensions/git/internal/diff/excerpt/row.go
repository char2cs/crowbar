package excerpt

import "github.com/char2cs/crowbar/extensions/git/internal/diff/scan"

type row struct {
	text    string
	oldLine int
	newLine int
	oldRows int
	newRows int
}

func (r row) holding(line []byte) (held row) {
	held = row{text: string(line), oldLine: r.oldLine, newLine: r.newLine, oldRows: 1, newRows: 1}
	if len(line) == 0 {
		return held
	}
	switch line[0] {
	case scan.AddedLine:
		held.oldRows = 0
	case scan.RemovedLine:
		held.newRows = 0
	case scan.NoNewlineLine:
		held.oldRows, held.newRows = 0, 0
	}
	return held
}

func (r row) after() row {
	return row{oldLine: r.oldLine + r.oldRows, newLine: r.newLine + r.newRows}
}

func (r row) isPart() bool {
	return r.oldRows+r.newRows > 0
}

func (r row) isAt(
	side string,
	line int,
) bool {
	if side == oldSide {
		return r.oldRows > 0 && r.oldLine == line
	}
	return r.newRows > 0 && r.newLine == line
}
