package discovery

type slashDetailResult struct {
	candidates []slashCandidate
	warning    string
	err        error
}
