package token

type tokenEntry struct {
	token   string
	owner   string
	servers map[string]struct{}
}
