package audit

type auditor struct {
	session Session
}

func New(session Session) Probe {
	return auditor{session: session}
}
