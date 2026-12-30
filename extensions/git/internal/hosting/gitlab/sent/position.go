package sent

type Position struct {
	PositionType string `json:"position_type"`
	BaseSha      string `json:"base_sha"`
	HeadSha      string `json:"head_sha"`
	StartSha     string `json:"start_sha"`
	NewPath      string `json:"new_path"`
	OldPath      string `json:"old_path"`
	NewLine      int    `json:"new_line"`
	OldLine      int    `json:"old_line,omitempty"`
}
