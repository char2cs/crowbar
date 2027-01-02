package dialog

type Options struct {
	InRepository bool     `json:"inRepository"`
	Repositories []Choice `json:"repositories"`
	ChangedFiles int      `json:"changedFiles"`
}
