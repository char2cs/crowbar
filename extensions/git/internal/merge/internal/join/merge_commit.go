package join

func (m *Merger) mergeCommit(
	dir string,
	branch string,
) error {
	return m.Stoppable(dir, "merge --no-ff", "merge", "--no-ff", "--no-edit", "--", branch)
}
