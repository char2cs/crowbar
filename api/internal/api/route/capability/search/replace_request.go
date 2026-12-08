package search

import (
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/search"
)

type replaceRequest struct {
	Query         string `json:"query"`
	Replacement   string `json:"replacement"`
	Scope         string `json:"scope"`
	CaseSensitive bool   `json:"caseSensitive"`
	WholeWord     bool   `json:"wholeWord"`
	Regex         bool   `json:"regex"`
}

func (r replaceRequest) toWorkbench() workbench.ReplaceRequest {
	return workbench.ReplaceRequest{
		Query:         r.Query,
		Replacement:   r.Replacement,
		Scope:         r.Scope,
		CaseSensitive: r.CaseSensitive,
		WholeWord:     r.WholeWord,
		Regex:         r.Regex,
	}
}
