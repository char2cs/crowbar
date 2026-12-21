package lex

type TokenKind int

const (
	TokenEnd TokenKind = iota
	TokenIdent
	TokenWord
	TokenPunct
	TokenArrow
)
