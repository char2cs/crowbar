package model

type ContributionConfirm struct {
	Title        string `json:"title"`
	Body         string `json:"body"`
	ConfirmLabel string `json:"confirmLabel"`
	Destructive  bool   `json:"destructive"`
}
