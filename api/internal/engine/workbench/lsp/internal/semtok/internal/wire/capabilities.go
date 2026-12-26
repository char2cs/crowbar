package wire

type Capabilities struct {
	Provider *Provider `json:"semanticTokensProvider"`
}
