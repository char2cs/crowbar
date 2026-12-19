package exclude

const (
	excludeGit     = ".git"
	excludeSvn     = ".svn"
	excludeHg      = ".hg"
	excludeCVS     = "CVS"
	excludeDSStore = ".DS_Store"
)

func Names() []string {
	return []string{excludeGit, excludeSvn, excludeHg, excludeCVS, excludeDSStore}
}

func Is(
	name string,
) bool {
	switch name {
	case excludeGit, excludeSvn, excludeHg, excludeCVS, excludeDSStore:
		return true
	default:
		return false
	}
}
