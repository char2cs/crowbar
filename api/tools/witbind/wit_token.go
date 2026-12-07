package main

type witToken struct {
	Kind    witTokenKind
	Text    string
	Escaped bool
	Line    int
}
