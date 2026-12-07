package browser

type pendingCall struct {
	attachment *attachment
	replies    chan reply
}

func (c pendingCall) deliver(r reply) {
	select {
	case c.replies <- r:
	default:
	}
}
