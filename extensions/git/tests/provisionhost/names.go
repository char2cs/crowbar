package provisionhost

type Names struct {
	Queue []string
}

func (n *Names) Short() string {
	next := n.Queue[0]
	n.Queue = n.Queue[1:]
	return next
}
