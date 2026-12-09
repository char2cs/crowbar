package forge

const (
	statusOpen   = "open"
	statusMerged = "merged"
	statusClosed = "closed"
)

type pull struct {
	Number int
	Status string
	URL    string
	Title  string
	Head   string
	Base   string
	Sha    string
}

func (p pull) info() PRInfo {
	return PRInfo{Number: p.Number, Status: p.Status, URL: p.URL, Title: p.Title, TargetBranch: p.Base}
}

func (p pull) link() PRLink {
	return PRLink{Head: p.Head, Base: p.Base, Number: p.Number, Status: p.Status, URL: p.URL, Title: p.Title}
}

func (p pull) outranks(current pull) bool {
	candidateOpen := p.Status == statusOpen
	currentOpen := current.Status == statusOpen
	if candidateOpen != currentOpen {
		return candidateOpen
	}
	return p.Number > current.Number
}
