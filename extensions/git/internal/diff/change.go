package diff

type change struct {
	path      string
	staged    bool
	untracked bool
}
