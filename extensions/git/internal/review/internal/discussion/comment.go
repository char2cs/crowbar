package discussion

type Comment struct {
	Author     string
	IsAgent    bool
	ProviderID string
	ChatID     string
	Body       string
}
