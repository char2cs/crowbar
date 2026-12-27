package save

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli/output"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fault"
)

const longestReport = 1 << 16

func (m saver) Commit(req CommitRequest) error {
	if err := m.Stage(req.Dir, req.Chosen); err != nil {
		return err
	}
	if err := m.unstage(req.Dir, req.Leaving); err != nil {
		return err
	}
	args := []string{"commit", "--quiet", "-m", req.Subject}
	if req.Body != "" {
		args = append(args, "-m", req.Body)
	}
	report := output.NewHead(longestReport)
	result, err := m.session.Stream(req.Dir, report, args...)
	if err != nil {
		return err
	}
	result.Stdout = report.String()
	return fault.Classify("commit", result)
}

func New(session Session) Committer {
	return saver{session: session}
}
