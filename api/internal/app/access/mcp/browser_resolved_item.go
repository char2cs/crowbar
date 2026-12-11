package mcp

import (
	"encoding/json"
	"fmt"
)

const (
	browserDetailRefs   = "refs"
	browserDetailText   = "text"
	browserDetailHTML   = "html"
	browserDetailStyles = "styles"
	browserDefaultMatch = "selector"
)

type browserResolvedItem struct {
	Found     bool            `json:"found"`
	Ref       string          `json:"ref"`
	MatchedBy string          `json:"matchedBy"`
	Text      string          `json:"text"`
	HTML      string          `json:"html"`
	Styles    json.RawMessage `json:"styles"`
}

func (r browserResolvedItem) found(
	detail string,
) (
	text string,
) {
	how := r.MatchedBy
	if how == "" {
		how = browserDefaultMatch
	}
	text = fmt.Sprintf("found %s (%s)", r.Ref, how)
	switch detail {
	case browserDetailText:
		text += "\n  text: " + r.Text
	case browserDetailHTML:
		text += "\n  html: " + r.HTML
	case browserDetailStyles:
		if len(r.Styles) > 0 {
			text += "\n  styles: " + string(r.Styles)
		}
	}
	return text
}
