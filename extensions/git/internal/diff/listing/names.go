package listing

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli/output"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
)

const (
	longestBytes = 64 << 10
	onePath      = 1
	bothPaths    = 2
)

type names struct {
	records *output.Lines
	visit   func(found name) error
	due     int
	oldPath string
}

func newNames(visit func(found name) error) (reading *names) {
	reading = &names{visit: visit}
	reading.records = output.NewRecords(longestBytes, reading.record)
	return reading
}

func (n *names) Write(data []byte) (
	taken int,
	err error,
) {
	return n.records.Write(data)
}

func (n *names) record(record []byte) error {
	switch n.due {
	case bothPaths:
		n.oldPath = string(record)
	case onePath:
		n.due = 0
		return n.visit(name{at: scan.Position{Path: string(record)}, oldPath: n.oldPath})
	default:
		n.oldPath = ""
		n.due = pathsAfter(record) + 1
	}
	n.due--
	return nil
}

func pathsAfter(status []byte) int {
	if len(status) == 0 {
		return 0
	}
	if status[0] == 'R' || status[0] == 'C' {
		return bothPaths
	}
	return onePath
}
