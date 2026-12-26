package port

type Ownership interface {
	Owns(path string) bool
}
