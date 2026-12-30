package subtree

type Anchor struct {
	Entries []string
	Moved   func()
}
