package merge

import "slices"

func (m *Service) Commit(req CommitRequest) error {
	for _, path := range req.Chosen {
		if err := m.require("stage file", req.Dir, "add", "--", path); err != nil {
			return err
		}
	}
	for _, path := range req.Staged {
		if slices.Contains(req.Chosen, path) {
			continue
		}
		if err := m.require("unstage file", req.Dir, "restore", "--staged", "--", path); err != nil {
			return err
		}
	}
	args := []string{"commit", "-m", req.Subject}
	if req.Body != "" {
		args = append(args, "-m", req.Body)
	}
	result, err := m.run(req.Dir, args...)
	if err != nil {
		return err
	}
	return classify("commit", result)
}
