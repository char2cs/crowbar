package port

type Forge interface {
	ProtectedBranches(cwd string) []string
}
