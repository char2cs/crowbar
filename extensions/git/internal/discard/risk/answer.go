package risk

type Answer struct {
	Label            string       `json:"label"`
	Branch           string       `json:"branch"`
	DefaultBranch    bool         `json:"defaultBranch"`
	UncommittedFiles int          `json:"uncommittedFiles"`
	UnmergedCommits  int          `json:"unmergedCommits"`
	Branches         []BranchRisk `json:"branches"`
	Threads          int          `json:"threads"`
}
