package connectref

type Endpoint struct {
	Argv []string
	Env  []string
	Run  ConnectExec
}
