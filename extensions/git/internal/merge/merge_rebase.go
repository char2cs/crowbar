package merge

func (m *Service) rebaseThenFastForward(req Request) error {
	if err := m.stoppable(req.ChildPath, "rebase", "rebase", req.ParentBranch); err != nil {
		return err
	}
	result, err := m.run(req.ParentPath, "merge", "--ff-only", "--", req.ChildBranch)
	if err != nil {
		return err
	}
	return classify("merge --ff-only", result)
}
