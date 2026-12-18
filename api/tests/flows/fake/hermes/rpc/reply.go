package rpc

type Reply struct {
	Result any
	Fail   *Failure
	After  func()
}
