package model

type ContributionAction struct {
	ID        string                      `json:"id"`
	Surface   string                      `json:"surface"`
	Placement string                      `json:"placement"`
	Label     string                      `json:"label"`
	Icon      string                      `json:"icon"`
	Tooltip   string                      `json:"tooltip"`
	Order     string                      `json:"order"`
	Parent    string                      `json:"parent"`
	On        string                      `json:"on"`
	Input     *ContributionDirectoryInput `json:"input,omitempty"`
	Hold      bool                        `json:"hold"`
	Retry     bool                        `json:"retry"`
	Opens     *ContributionOpens          `json:"opens,omitempty"`
	Confirm   *ContributionConfirm        `json:"confirm,omitempty"`
}
