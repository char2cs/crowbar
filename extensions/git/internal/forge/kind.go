package forge

import "strings"

type Kind string

const (
	KindNone   Kind = "none"
	KindGitHub Kind = "github"
	KindGitLab Kind = "gitlab"
)

const (
	githubHost = "github.com"
	gitlabHost = "gitlab"
)

func KindOf(remote string) Kind {
	lower := strings.ToLower(remote)
	if strings.Contains(lower, githubHost) {
		return KindGitHub
	}
	if strings.Contains(lower, gitlabHost) {
		return KindGitLab
	}
	return KindNone
}

func (k Kind) tool() string {
	if k == KindGitLab {
		return toolGlab
	}
	return toolGH
}
