package lex

type witTokenKind int

const (
	TokenEnd witTokenKind = iota
	TokenIdent
	TokenWord
	TokenPunct
	TokenArrow
)
