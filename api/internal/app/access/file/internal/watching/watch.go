package watching

type Watch struct {
	Key      string
	Root     string
	Space    string
	Patterns []string
	Failed   bool
}
