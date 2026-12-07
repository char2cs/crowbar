package semtok

import "encoding/json"

type semanticTokensProvider struct {
	Legend struct {
		TokenTypes     []string `json:"tokenTypes"`
		TokenModifiers []string `json:"tokenModifiers"`
	} `json:"legend"`
	Full  json.RawMessage `json:"full"`
	Range json.RawMessage `json:"range"`
}
