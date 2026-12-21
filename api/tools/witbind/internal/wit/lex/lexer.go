package lex

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/fault"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/ident"
)

const (
	witLineComment  = "//"
	witBlockOpen    = "/*"
	witBlockClose   = "*/"
	witArrowText    = "->"
	witWordPunct    = ".+-"
	witUnterminated = "unterminated block comment"
	witUnexpected   = "unexpected character %q"
)

type lexer struct {
	file string
	src  string
	pos  int
	line int
}

func Tokenize(
	file string,
	src string,
) (
	tokens []Token,
	err error,
) {
	l := &lexer{file: file, src: src, line: 1}
	return l.tokens()
}

func (l *lexer) tokens() (
	tokens []Token,
	err error,
) {
	for {
		if err = l.skipTrivia(); err != nil {
			return nil, err
		}
		if l.finished() {
			return append(tokens, Token{Kind: TokenEnd, Line: l.line}), nil
		}
		var token Token
		if token, err = l.scan(); err != nil {
			return nil, err
		}
		tokens = append(tokens, token)
	}
}

func (l *lexer) finished() bool {
	return l.pos >= len(l.src)
}

func (l *lexer) fail(message string) error {
	return &fault.SyntaxError{File: l.file, Line: l.line, Message: message}
}

func (l *lexer) skipTrivia() error {
	for !l.finished() {
		skipped, err := l.skipOne()
		if err != nil || !skipped {
			return err
		}
	}
	return nil
}

func (l *lexer) skipOne() (
	skipped bool,
	err error,
) {
	rest := l.src[l.pos:]
	isSpace := isWitSpace(rest[0])
	isLine := strings.HasPrefix(rest, witLineComment)
	isBlock := strings.HasPrefix(rest, witBlockOpen)
	if isSpace {
		l.skipSpace()
	}
	if isLine {
		l.skipLine()
	}
	if isBlock {
		err = l.skipBlock()
	}
	return isSpace || isLine || isBlock, err
}

func (l *lexer) skipSpace() {
	for !l.finished() && isWitSpace(l.src[l.pos]) {
		l.advance()
	}
}

func (l *lexer) skipLine() {
	for !l.finished() && l.src[l.pos] != '\n' {
		l.pos++
	}
}

func (l *lexer) skipBlock() error {
	depth := 0
	for !l.finished() {
		depth += l.blockStep()
		if depth == 0 {
			return nil
		}
	}
	return l.fail(witUnterminated)
}

func (l *lexer) blockStep() (delta int) {
	rest := l.src[l.pos:]
	if strings.HasPrefix(rest, witBlockOpen) {
		l.pos += len(witBlockOpen)
		return 1
	}
	if strings.HasPrefix(rest, witBlockClose) {
		l.pos += len(witBlockClose)
		return -1
	}
	l.advance()
	return 0
}

func (l *lexer) advance() {
	if l.src[l.pos] == '\n' {
		l.line++
	}
	l.pos++
}

func (l *lexer) scan() (
	token Token,
	err error,
) {
	c := l.src[l.pos]
	if isWitIdentStart(c) {
		return l.scanIdent(), nil
	}
	if isWitDigit(c) {
		return l.scanWord(), nil
	}
	if strings.HasPrefix(l.src[l.pos:], witArrowText) {
		l.pos += len(witArrowText)
		return Token{Kind: TokenArrow, Text: witArrowText, Line: l.line}, nil
	}
	if strings.IndexByte(ident.Punctuation, c) >= 0 {
		l.pos++
		return Token{Kind: TokenPunct, Text: string(c), Line: l.line}, nil
	}
	return Token{}, l.fail(fmt.Sprintf(witUnexpected, c))
}

func (l *lexer) scanIdent() Token {
	escaped := l.src[l.pos] == ident.EscapeMark
	if escaped {
		l.pos++
	}
	start := l.pos
	for !l.finished() && isWitIdentPart(l.src[l.pos]) {
		l.pos++
	}
	return Token{Kind: TokenIdent, Text: l.src[start:l.pos], Escaped: escaped, Line: l.line}
}

func (l *lexer) scanWord() Token {
	start := l.pos
	for !l.finished() && isWitWordPart(l.src[l.pos]) {
		l.pos++
	}
	for l.src[l.pos-1] == '.' {
		l.pos--
	}
	return Token{Kind: TokenWord, Text: l.src[start:l.pos], Line: l.line}
}

func isWitSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

func isWitDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

func isWitLetter(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func isWitIdentStart(c byte) bool {
	return isWitLetter(c) || c == '_' || c == ident.EscapeMark
}

func isWitIdentPart(c byte) bool {
	return isWitLetter(c) || isWitDigit(c) || c == '-' || c == '_'
}

func isWitWordPart(c byte) bool {
	return isWitLetter(c) || isWitDigit(c) || strings.IndexByte(witWordPunct, c) >= 0
}
