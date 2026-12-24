package checkout

type Entry struct {
	Path     string
	Branch   string
	Head     string
	Prunable bool
	Locked   bool
}
