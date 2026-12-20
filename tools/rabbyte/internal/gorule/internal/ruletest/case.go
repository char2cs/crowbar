package ruletest

type Case struct {
	Name  string
	Dir   string
	Files map[string]string
	Peers map[string]map[string]string
	Want  []string
}
