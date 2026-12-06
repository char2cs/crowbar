package binpath

const gitName = "git"

func Git() string {
	return lookup(gitName)
}

func InvalidateGit() {}

func RecoverGit() bool {
	return false
}
