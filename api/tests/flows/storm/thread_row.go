package storm

type threadRow struct {
	Kind string `json:"kind"`
	Body struct {
		AskID      string `json:"askId"`
		Answerable bool   `json:"answerable"`
		ShellID    string `json:"shellId"`
		Phase      string `json:"phase"`
	} `json:"body"`
}
