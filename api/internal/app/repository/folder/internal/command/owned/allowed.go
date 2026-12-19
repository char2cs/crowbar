package owned

type OwnerAllowed interface {
	Allows(path string) bool
}
