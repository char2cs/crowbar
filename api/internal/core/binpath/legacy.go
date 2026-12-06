package binpath

const gitName = "git"

var gitResolver = NewResolver()

func Git() string {
	return gitResolver.Program(gitName)
}

func InvalidateGit() {
	gitResolver.Invalidate(gitName)
}

func RecoverGit() bool {
	return gitResolver.Recover(gitName)
}
