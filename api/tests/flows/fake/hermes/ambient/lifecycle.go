package ambient

type Lifecycle interface {
	DropConns()
	LoseSessions() error
}
