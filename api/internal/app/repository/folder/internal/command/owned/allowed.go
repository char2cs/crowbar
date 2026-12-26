package owned

type Allowed interface {
	Allows(path string) bool
}
