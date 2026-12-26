package health

const (
	statusOK     = "ok"
	statusHalted = "halted"
	noDetail     = "no reason given"
)

type Report struct {
	Data struct {
		Status string `json:"status"`
		PID    int    `json:"pid"`
		Detail struct {
			Message string `json:"message"`
		} `json:"detail"`
	} `json:"data"`
}

func (r Report) Verdict() (
	verdict error,
	settled bool,
) {
	switch r.Data.Status {
	case statusOK:
		return nil, true
	case statusHalted:
		return &HaltedError{Message: r.haltMessage()}, true
	default:
		return nil, false
	}
}

func (r Report) haltMessage() string {
	if r.Data.Detail.Message == "" {
		return noDetail
	}
	return r.Data.Detail.Message
}
