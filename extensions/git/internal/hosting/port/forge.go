package port

type Forge interface {
	Lister
	Inspector
	Reviewer
	Proposer
	Triage
}
