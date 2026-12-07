package main

type witTokenKind int

const (
	witTokenEnd witTokenKind = iota
	witTokenIdent
	witTokenWord
	witTokenPunct
	witTokenArrow
)
