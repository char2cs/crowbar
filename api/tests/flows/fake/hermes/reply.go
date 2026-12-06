package hermesfake

type reply struct {
	result any
	fail   *failure
	after  func()
}
