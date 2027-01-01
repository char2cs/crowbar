package move

type Withdrawal struct {
	RequestID string
	Reason    string
}

func (w Withdrawal) Concerns(
	pending Move,
) bool {
	return w.RequestID == "" || w.RequestID == pending.RequestID
}
