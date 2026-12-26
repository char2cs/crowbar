package port

type Avatars interface {
	OwnerImage(repo string) (
		image []byte,
		err error,
	)
}
