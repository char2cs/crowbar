package pull

type PullReader interface {
	PullRequestForBranch(cwd string, branch string) (info *PRInfo, err error)
	OpenPullRequests(cwd string) (open []PRLink, err error)
}
