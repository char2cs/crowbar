package repoimport

type Forge interface {
	ProtectedBranches(cwd string) []string
}
