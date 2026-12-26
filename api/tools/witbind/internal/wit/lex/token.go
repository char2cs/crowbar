package lex

type Token struct {
	Kind    TokenKind
	Text    string
	Escaped bool
	Line    int
}
