package merge

type Request struct {
	Strategy     Strategy
	ParentPath   string
	ParentBranch string
	ChildPath    string
	ChildBranch  string
	Subject      string
}
