package stack

type opened struct {
	name  string
	close Closer
}
