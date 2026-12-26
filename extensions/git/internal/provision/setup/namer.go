package setup

const (
	maxNameAttempts = 20
	namePrefix      = "chat-"
)

type Namer interface {
	BranchFor(
		repo string,
		requested string,
	) (
		branch string,
		err error,
	)
}
