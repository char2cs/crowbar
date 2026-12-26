package lex

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/fault"
)

type witLexerTokensCase struct {
	name string
	src  string
	want []Token
}

func (tc witLexerTokensCase) check(t *testing.T) {
	got, err := Tokenize("f.wit", tc.src)
	if err != nil {
		t.Fatalf("tokens: %v", err)
	}
	if len(got) != len(tc.want) {
		t.Fatalf("tokens = %+v, want %+v", got, tc.want)
	}
	for i := range got {
		if got[i] != tc.want[i] {
			t.Fatalf("token %d = %+v, want %+v", i, got[i], tc.want[i])
		}
	}
}

func TestWitLexerTokens(t *testing.T) {
	cases := []witLexerTokensCase{
		{
			name: "identifiers punctuation and arrow",
			src:  "a-b: func() -> u8;",
			want: []Token{
				{Kind: TokenIdent, Text: "a-b", Line: 1},
				{Kind: TokenPunct, Text: ":", Line: 1},
				{Kind: TokenIdent, Text: "func", Line: 1},
				{Kind: TokenPunct, Text: "(", Line: 1},
				{Kind: TokenPunct, Text: ")", Line: 1},
				{Kind: TokenArrow, Text: "->", Line: 1},
				{Kind: TokenIdent, Text: "u8", Line: 1},
				{Kind: TokenPunct, Text: ";", Line: 1},
				{Kind: TokenEnd, Line: 1},
			},
		},
		{
			name: "escaped identifier",
			src:  "%list",
			want: []Token{
				{Kind: TokenIdent, Text: "list", Escaped: true, Line: 1},
				{Kind: TokenEnd, Line: 1},
			},
		},
		{
			name: "version drops the trailing dot",
			src:  "@0.2.0.{",
			want: []Token{
				{Kind: TokenPunct, Text: "@", Line: 1},
				{Kind: TokenWord, Text: "0.2.0", Line: 1},
				{Kind: TokenPunct, Text: ".", Line: 1},
				{Kind: TokenPunct, Text: "{", Line: 1},
				{Kind: TokenEnd, Line: 1},
			},
		},
		{
			name: "prerelease version",
			src:  "1.0.0-rc.1+b",
			want: []Token{
				{Kind: TokenWord, Text: "1.0.0-rc.1+b", Line: 1},
				{Kind: TokenEnd, Line: 1},
			},
		},
		{
			name: "comments and lines",
			src:  "a // line\n/* block /* nested */ still */ b",
			want: []Token{
				{Kind: TokenIdent, Text: "a", Line: 1},
				{Kind: TokenIdent, Text: "b", Line: 2},
				{Kind: TokenEnd, Line: 2},
			},
		},
		{
			name: "placeholder",
			src:  "_",
			want: []Token{
				{Kind: TokenIdent, Text: "_", Line: 1},
				{Kind: TokenEnd, Line: 1},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

type witLexerErrorsCase struct {
	name string
	src  string
	line int
}

func (tc witLexerErrorsCase) check(t *testing.T) {
	_, err := Tokenize("f.wit", tc.src)
	var syntax *fault.SyntaxError
	if !errors.As(err, &syntax) {
		t.Fatalf("error = %v, want a syntax error", err)
	}
	if syntax.Line != tc.line || syntax.File != "f.wit" {
		t.Fatalf("error at %s:%d, want f.wit:%d", syntax.File, syntax.Line, tc.line)
	}
}

func TestWitLexerErrors(t *testing.T) {
	cases := []witLexerErrorsCase{
		{name: "unterminated block comment", src: "a\n/* open", line: 2},
		{name: "unexpected character", src: "a\n\n#", line: 3},
		{name: "lone dash", src: "-", line: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
