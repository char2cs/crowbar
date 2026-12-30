package request

type Review struct {
	Repository string   `json:"repository"`
	Number     int      `json:"number"`
	Commit     string   `json:"commit"`
	Verdict    string   `json:"verdict"`
	Text       string   `json:"text"`
	Remarks    []Remark `json:"remarks"`
}
