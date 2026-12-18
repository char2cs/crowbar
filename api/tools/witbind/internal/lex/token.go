package lex

type Token struct {
	Kind    tokenKind
	Text    string
	Escaped bool
	Line    int
}
