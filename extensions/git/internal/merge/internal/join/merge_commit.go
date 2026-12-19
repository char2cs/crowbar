package join

func (m merger) mergeCommit(
	dir string,
	branch string,
) error {
	return m.leaver.Stoppable(dir, "merge --no-ff", "merge", "--no-ff", "--no-edit", "--", branch)
}
