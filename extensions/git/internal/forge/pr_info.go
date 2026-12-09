package forge

type PRInfo struct {
	Number       int    `json:"number"`
	Status       string `json:"status"`
	URL          string `json:"url"`
	Title        string `json:"title"`
	TargetBranch string `json:"targetBranch"`
}
