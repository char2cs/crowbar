package ruletest

type Case struct {
	Name  string
	Dir   string
	Files map[string]string
	Want  []string
}
