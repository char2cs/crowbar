package porcelain

import (
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli/output"
)

type WorkScan struct {
	records *output.Lines
	work    Work
	origin  bool
}

func NewWorkScan() (scan *WorkScan) {
	scan = &WorkScan{}
	scan.records = output.NewRecords(longestRecord, scan.record)
	return scan
}

func (s *WorkScan) Write(data []byte) (
	taken int,
	err error,
) {
	return s.records.Write(data)
}

func (s *WorkScan) Work() Work {
	return s.work
}

func (s *WorkScan) record(record []byte) error {
	if s.origin || len(record) == 0 {
		s.origin = false
		return nil
	}
	switch record[0] {
	case renamedRecord:
		s.origin = true
		s.work.Uncommitted++
	case unmergedRecord:
		s.work.Conflicted = true
		s.work.Uncommitted++
	case ordinaryRecord, untrackedRecord:
		s.work.Uncommitted++
	case headerRecord:
		s.header(string(record))
	}
	return nil
}

func (s *WorkScan) header(line string) {
	if branch, named := strings.CutPrefix(line, prefixHead); named {
		s.work.Branch = branch
	}
}
