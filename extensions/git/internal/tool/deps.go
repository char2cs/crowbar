package tool

type Deps struct {
	BranchOut BranchOuter
	Rename    BranchRenamer
	Reader    ThreadReader
	Writer    ThreadWriter
	Scopes    Scopes
	Pending   Pending
}
