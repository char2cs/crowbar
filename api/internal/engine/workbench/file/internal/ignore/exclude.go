package ignore

const (
	excludeGit     = ".git"
	excludeSvn     = ".svn"
	excludeHg      = ".hg"
	excludeCVS     = "CVS"
	excludeDSStore = ".DS_Store"
)

func ExcludedNames() []string {
	return []string{excludeGit, excludeSvn, excludeHg, excludeCVS, excludeDSStore}
}

func IsExcluded(
	name string,
) bool {
	switch name {
	case excludeGit, excludeSvn, excludeHg, excludeCVS, excludeDSStore:
		return true
	default:
		return false
	}
}
