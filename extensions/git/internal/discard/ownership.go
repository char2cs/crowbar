package discard

type Ownership interface {
	Owns(path string) bool
}
