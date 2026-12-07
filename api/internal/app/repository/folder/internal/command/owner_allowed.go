package command

type OwnerAllowed interface {
	Allows(path string) bool
}
