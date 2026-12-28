package porcelain

import (
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli/output"
)

const (
	longestRecord     = 64 << 10
	aheadBehindParts  = 2
	ordinaryFields    = 9
	renamedFields     = 10
	unmergedFields    = 11
	statusCodeField   = 1
	ordinaryPath      = 8
	renamedPath       = 9
	unmergedPath      = 10
	noChange          = '.'
	prefixHead        = "# branch.head "
	prefixUpstream    = "# branch.upstream "
	prefixAheadBehind = "# branch.ab "
	prefixOrdinary    = "1 "
	prefixRenamed     = "2 "
	prefixUnmerged    = "u "
	prefixUntracked   = "? "
	prefixIgnored     = "! "
	headerRecord      = '#'
	ordinaryRecord    = '1'
	renamedRecord     = '2'
	unmergedRecord    = 'u'
	untrackedRecord   = '?'
)

type SnapshotScan struct {
	each    func(entry Entry)
	records *output.Lines
	snap    Snapshot
	origin  bool
}

func NewSnapshotScan(each func(entry Entry)) (scan *SnapshotScan) {
	scan = &SnapshotScan{each: each}
	scan.records = output.NewRecords(longestRecord, scan.record)
	return scan
}

func (s *SnapshotScan) Write(data []byte) (
	taken int,
	err error,
) {
	return s.records.Write(data)
}

func (s *SnapshotScan) Snapshot() Snapshot {
	return s.snap
}

func (s *SnapshotScan) record(record []byte) error {
	if s.origin {
		s.origin = false
		return nil
	}
	text := string(record)
	s.apply(text)
	s.origin = strings.HasPrefix(text, prefixRenamed)
	return nil
}

func (s *SnapshotScan) apply(record string) {
	switch {
	case strings.HasPrefix(record, prefixHead):
		s.snap.Branch = strings.Clone(strings.TrimPrefix(record, prefixHead))
	case strings.HasPrefix(record, prefixUpstream):
		s.snap.Upstream = strings.Clone(strings.TrimPrefix(record, prefixUpstream))
	case strings.HasPrefix(record, prefixAheadBehind):
		s.snap.Ahead, s.snap.Behind = parseAheadBehind(strings.TrimPrefix(record, prefixAheadBehind))
	case strings.HasPrefix(record, prefixOrdinary):
		s.ordinary(record)
	case strings.HasPrefix(record, prefixRenamed):
		s.renamed(record)
	case strings.HasPrefix(record, prefixUnmerged):
		s.unmerged(record)
	case strings.HasPrefix(record, prefixUntracked):
		s.each(Entry{Path: strings.TrimPrefix(record, prefixUntracked), Kind: KindUntracked})
	case strings.HasPrefix(record, prefixIgnored):
		s.each(Entry{Path: strings.TrimPrefix(record, prefixIgnored), Kind: KindIgnored})
	}
}

func parseAheadBehind(ab string) (
	ahead int,
	behind int,
) {
	parts := strings.Fields(ab)
	if len(parts) != aheadBehindParts {
		return 0, 0
	}
	ahead, aheadErr := strconv.Atoi(strings.TrimPrefix(parts[0], "+"))
	behind, behindErr := strconv.Atoi(strings.TrimPrefix(parts[1], "-"))
	if aheadErr != nil || behindErr != nil {
		return 0, 0
	}
	return ahead, behind
}

func (s *SnapshotScan) ordinary(record string) {
	parts := strings.SplitN(record, " ", ordinaryFields)
	if len(parts) < ordinaryFields {
		return
	}
	s.changed(Entry{Path: parts[ordinaryPath], Kind: kindOf(parts[statusCodeField])})
}

func (s *SnapshotScan) renamed(record string) {
	parts := strings.SplitN(record, " ", renamedFields)
	if len(parts) < renamedFields {
		return
	}
	s.changed(Entry{Path: parts[renamedPath], Kind: KindRenamed})
}

func (s *SnapshotScan) unmerged(record string) {
	parts := strings.SplitN(record, " ", unmergedFields)
	if len(parts) < unmergedFields {
		return
	}
	s.changed(Entry{Path: parts[unmergedPath], Kind: KindModified, Conflicted: true})
}

func (s *SnapshotScan) changed(entry Entry) {
	s.snap.Uncommitted = true
	s.each(entry)
}

func kindOf(xy string) Kind {
	if len(xy) < aheadBehindParts {
		return KindModified
	}
	letter := xy[1]
	if letter == noChange {
		letter = xy[0]
	}
	return kindOfLetter(letter)
}

func kindOfLetter(letter byte) Kind {
	switch letter {
	case 'A':
		return KindAdded
	case 'D':
		return KindDeleted
	case 'R', 'C':
		return KindRenamed
	default:
		return KindModified
	}
}
