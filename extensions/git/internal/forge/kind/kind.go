package kind

import (
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/run"
)

type Kind string

const (
	None   Kind = "none"
	GitHub Kind = "github"
	GitLab Kind = "gitlab"
)

const (
	githubHost = "github.com"
	gitlabHost = "gitlab"
)

func Of(remote string) Kind {
	lower := strings.ToLower(remote)
	if strings.Contains(lower, githubHost) {
		return GitHub
	}
	if strings.Contains(lower, gitlabHost) {
		return GitLab
	}
	return None
}

func (k Kind) Tool() string {
	if k == GitLab {
		return run.ToolGlab
	}
	return run.ToolGH
}
