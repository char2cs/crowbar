package repoimport

type Avatars interface {
	OwnerImage(repo string) (
		image []byte,
		err error,
	)
}
