package merge

func (m *Service) mergeCommit(
	dir string,
	branch string,
) error {
	return m.stoppable(dir, "merge --no-ff", "merge", "--no-ff", "--no-edit", "--", branch)
}
