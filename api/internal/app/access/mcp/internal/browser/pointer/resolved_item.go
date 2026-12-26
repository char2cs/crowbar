package pointer

import (
	"encoding/json"
	"fmt"
)

const (
	DetailRefs   = "refs"
	DetailText   = "text"
	DetailHTML   = "html"
	DetailStyles = "styles"
	defaultMatch = "selector"
)

type ResolvedItem struct {
	Found     bool            `json:"found"`
	Ref       string          `json:"ref"`
	MatchedBy string          `json:"matchedBy"`
	Text      string          `json:"text"`
	HTML      string          `json:"html"`
	Styles    json.RawMessage `json:"styles"`
}

func (r ResolvedItem) Describe(
	detail string,
) (
	text string,
) {
	how := r.MatchedBy
	if how == "" {
		how = defaultMatch
	}
	text = fmt.Sprintf("found %s (%s)", r.Ref, how)
	switch detail {
	case DetailText:
		text += "\n  text: " + r.Text
	case DetailHTML:
		text += "\n  html: " + r.HTML
	case DetailStyles:
		if len(r.Styles) > 0 {
			text += "\n  styles: " + string(r.Styles)
		}
	}
	return text
}
