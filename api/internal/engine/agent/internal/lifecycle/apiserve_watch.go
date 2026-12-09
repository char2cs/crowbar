package lifecycle

type ApiserveWatch struct {
	conns *RunnerConns
}

func NewApiserveWatch(
	conns *RunnerConns,
) *ApiserveWatch {
	return &ApiserveWatch{conns: conns}
}

func (w *ApiserveWatch) Exit(
	runnerID string,
	onExit func(lost string),
) bool {
	conn, ok := w.conns.Get(runnerID)
	if !ok {
		return false
	}
	go func() {
		<-conn.Gone()
		if conn.Detached() {
			return
		}
		onExit(conn.LostReason())
	}()
	return true
}
