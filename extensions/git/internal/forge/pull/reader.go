package pull

type Reader interface {
	PullRequestForBranch(cwd, branch string) (info *PRInfo, err error)
	OpenPullRequests(cwd string) (open []PRLink, err error)
}
