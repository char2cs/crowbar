package save

import (
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fault"
)

func (m saver) Commit(req CommitRequest) error {
	for _, path := range req.Chosen {
		if err := m.session.Require("stage file", req.Dir, "add", "--", path); err != nil {
			return err
		}
	}
	for _, path := range req.Staged {
		if slices.Contains(req.Chosen, path) {
			continue
		}
		if err := m.session.Require("unstage file", req.Dir, "restore", "--staged", "--", path); err != nil {
			return err
		}
	}
	args := []string{"commit", "-m", req.Subject}
	if req.Body != "" {
		args = append(args, "-m", req.Body)
	}
	result, err := m.session.Run(req.Dir, args...)
	if err != nil {
		return err
	}
	return fault.Classify("commit", result)
}

func New(session Session) Committer {
	return saver{session: session}
}
