package pull

const (
	StatusOpen   = "open"
	StatusMerged = "merged"
	StatusClosed = "closed"
)

type Pull struct {
	Number int
	Status string
	URL    string
	Title  string
	Head   string
	Base   string
	Sha    string
}

func (p Pull) Info() PRInfo {
	return PRInfo{Number: p.Number, Status: p.Status, URL: p.URL, Title: p.Title, TargetBranch: p.Base}
}

func (p Pull) Link() PRLink {
	return PRLink{Head: p.Head, Base: p.Base, Number: p.Number, Status: p.Status, URL: p.URL, Title: p.Title}
}

func (p Pull) Outranks(current Pull) bool {
	candidateOpen := p.Status == StatusOpen
	currentOpen := current.Status == StatusOpen
	if candidateOpen != currentOpen {
		return candidateOpen
	}
	return p.Number > current.Number
}
