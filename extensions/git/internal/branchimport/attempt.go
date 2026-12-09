package branchimport

type attempt struct {
	space     string
	spaceRoot string
	repo      string
	branch    string
	path      string
	key       string
	parent    string
	thread    *string
	rev       uint64
}
