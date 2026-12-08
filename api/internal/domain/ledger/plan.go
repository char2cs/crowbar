package ledger

type Plan struct {
	Op    string     `json:"op"`
	Items []PlanItem `json:"items"`
}
