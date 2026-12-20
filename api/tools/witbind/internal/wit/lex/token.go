package lex

type Token struct {
	Kind    witTokenKind
	Text    string
	Escaped bool
	Line    int
}
