package rig

type sequenceNames struct {
	Queue []string
}

func (n *sequenceNames) Short() string {
	next := n.Queue[0]
	n.Queue = n.Queue[1:]
	return next
}
