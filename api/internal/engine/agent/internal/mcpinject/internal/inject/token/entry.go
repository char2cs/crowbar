package token

type entry struct {
	token   string
	owner   string
	servers map[string]struct{}
}
