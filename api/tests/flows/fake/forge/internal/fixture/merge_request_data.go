package fixture

type MergeRequestData struct {
	Protected     []string         `json:"protected"`
	MergeRequests []map[string]any `json:"merge_requests"`
}
