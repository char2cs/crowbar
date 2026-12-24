package porcelain

import (
	"strconv"
	"strings"
)

const (
	recordSeparator   = "\x00"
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
)

func ParseStatus(
	stdout string,
) (
	snap Snapshot,
) {
	origin := false
	for record := range strings.SplitSeq(stdout, recordSeparator) {
		if origin {
			origin = false
			continue
		}
		apply(&snap, record)
		origin = strings.HasPrefix(record, prefixRenamed)
	}
	return snap
}

func apply(
	snap *Snapshot,
	record string,
) {
	switch {
	case strings.HasPrefix(record, prefixHead):
		snap.Branch = strings.Clone(strings.TrimPrefix(record, prefixHead))
	case strings.HasPrefix(record, prefixUpstream):
		snap.Upstream = strings.Clone(strings.TrimPrefix(record, prefixUpstream))
	case strings.HasPrefix(record, prefixAheadBehind):
		snap.Ahead, snap.Behind = parseAheadBehind(strings.TrimPrefix(record, prefixAheadBehind))
	case strings.HasPrefix(record, prefixOrdinary):
		addOrdinary(snap, record)
	case strings.HasPrefix(record, prefixRenamed):
		addRenamed(snap, record)
	case strings.HasPrefix(record, prefixUnmerged):
		addUnmerged(snap, record)
	case strings.HasPrefix(record, prefixUntracked):
		addEntry(snap, strings.TrimPrefix(record, prefixUntracked), KindUntracked)
	case strings.HasPrefix(record, prefixIgnored):
		addEntry(snap, strings.TrimPrefix(record, prefixIgnored), KindIgnored)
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

func addOrdinary(
	snap *Snapshot,
	record string,
) {
	parts := strings.SplitN(record, " ", ordinaryFields)
	if len(parts) < ordinaryFields {
		return
	}
	addEntry(snap, parts[ordinaryPath], kindOf(parts[statusCodeField]))
}

func addRenamed(
	snap *Snapshot,
	record string,
) {
	parts := strings.SplitN(record, " ", renamedFields)
	if len(parts) < renamedFields {
		return
	}
	addEntry(snap, parts[renamedPath], KindRenamed)
}

func addUnmerged(
	snap *Snapshot,
	record string,
) {
	parts := strings.SplitN(record, " ", unmergedFields)
	if len(parts) < unmergedFields {
		return
	}
	snap.Conflicts = append(snap.Conflicts, strings.Clone(parts[unmergedPath]))
	addEntry(snap, parts[unmergedPath], KindModified)
}

func addEntry(
	snap *Snapshot,
	path string,
	kind Kind,
) {
	snap.Entries = append(snap.Entries, Entry{Path: strings.Clone(path), Kind: kind})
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
