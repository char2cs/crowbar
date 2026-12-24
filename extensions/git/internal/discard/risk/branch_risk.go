package risk

type BranchRisk struct {
	Branch string `json:"branch"`
	Risk   Risk   `json:"risk"`
}
