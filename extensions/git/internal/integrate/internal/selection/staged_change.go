package selection

type stagedChange struct {
	path     string
	removed  string
	unmerged bool
}

func (c stagedChange) isUnmerged() bool {
	return c.unmerged
}

func (c stagedChange) leftOut(
	chosen pathSet,
	skipped pathSet,
) (
	leaving []string,
) {
	pathSkipped := skipped.has(c.path)
	if pathSkipped {
		leaving = append(leaving, c.path)
	}
	orphaned := pathSkipped && !chosen.has(c.removed)
	leavesRemoved := skipped.has(c.removed) || orphaned
	if c.removed != "" && leavesRemoved {
		leaving = append(leaving, c.removed)
	}
	return leaving
}
