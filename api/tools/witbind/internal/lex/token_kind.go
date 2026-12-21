package lex

type tokenKind int

const (
	TokenEnd tokenKind = iota
	TokenIdent
	TokenWord
	TokenPunct
	TokenArrow
)
