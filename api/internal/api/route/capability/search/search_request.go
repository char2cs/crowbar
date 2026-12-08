package search

import (
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/search"
)

type searchRequest struct {
	Query         string   `json:"query"`
	CaseSensitive bool     `json:"caseSensitive"`
	WholeWord     bool     `json:"wholeWord"`
	Regex         bool     `json:"regex"`
	Include       []string `json:"include"`
	Exclude       []string `json:"exclude"`
}

func (r searchRequest) toWorkbench() workbench.SearchRequest {
	return workbench.SearchRequest{
		Query:         r.Query,
		CaseSensitive: r.CaseSensitive,
		WholeWord:     r.WholeWord,
		Regex:         r.Regex,
		Include:       r.Include,
		Exclude:       r.Exclude,
	}
}
