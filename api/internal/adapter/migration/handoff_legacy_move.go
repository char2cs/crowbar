package migration

type handoffLegacyMove struct {
	Phase     string `json:"phase"`
	RequestID string `json:"requestId"`
	To        string `json:"to"`
	Branch    string `json:"branch"`
	Base      string `json:"base"`
	BranchOut bool   `json:"branchOut"`
}
