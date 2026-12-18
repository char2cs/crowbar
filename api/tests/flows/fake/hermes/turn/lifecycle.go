package turn

type lifecycle interface {
	DropConns()
	LoseSessions() error
}
