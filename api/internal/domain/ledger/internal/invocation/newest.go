package invocation

type newest struct {
	seq int64
	id  string
}

func (n *newest) offer(
	seq int64,
	id string,
) {
	if n.id == "" || seq > n.seq {
		n.seq, n.id = seq, id
	}
}
