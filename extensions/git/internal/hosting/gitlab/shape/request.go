package shape

type Request struct {
	Issue
	Draft           bool   `json:"draft"`
	SourceBranch    string `json:"source_branch"`
	Sha             string `json:"sha"`
	SourceProjectID int64  `json:"source_project_id"`
	TargetProjectID int64  `json:"target_project_id"`
	DiffRefs        Refs   `json:"diff_refs"`
}
