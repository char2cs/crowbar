package handoffrecord

type Lock struct {
	LockOverride  *bool  `json:"lockOverride,omitempty"`
	MergeStrategy string `json:"mergeStrategy,omitempty"`
}
