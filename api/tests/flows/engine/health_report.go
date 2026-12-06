package engine

const (
	statusOK     = "ok"
	statusHalted = "halted"
	noDetail     = "no reason given"
)

type HealthReport struct {
	Data struct {
		Status string `json:"status"`
		Detail struct {
			Message string `json:"message"`
		} `json:"detail"`
	} `json:"data"`
}

func (r HealthReport) Verdict() (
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

func (r HealthReport) haltMessage() string {
	if r.Data.Detail.Message == "" {
		return noDetail
	}
	return r.Data.Detail.Message
}
