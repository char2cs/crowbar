package parse

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/contract"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/fault"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/ident"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/lex"
)

const (
	witExpectedKind     = "expected %s, found %q"
	witUnsupportedItem  = "unsupported declaration %q"
	witUnsupportedWorld = "unsupported world item %q"
	witNamedResults     = "named results are not supported"
	witWhatName         = "a name"
	witWhatWord         = "a version"
	witWhatType         = "a type"
	witWhatDeclaration  = "interface or world"
)

type witParser struct {
	file   string
	tokens []lex.Token
	pos    int
	err    error
	pkg    *contract.Package
}

func (p *witParser) peek() lex.Token {
	return p.tokens[p.pos]
}

func (p *witParser) peekAt(offset int) lex.Token {
	return p.tokens[min(p.pos+offset, len(p.tokens)-1)]
}

func (p *witParser) next() lex.Token {
	token := p.tokens[p.pos]
	if token.Kind != lex.TokenEnd {
		p.pos++
	}
	return token
}

func (p *witParser) failed() bool {
	return p.err != nil
}

func (p *witParser) fail(message string) {
	if p.err == nil {
		p.err = &fault.SyntaxError{File: p.file, Line: p.peek().Line, Message: message}
	}
}

func (p *witParser) failExpected(what string) {
	p.fail(fmt.Sprintf(witExpectedKind, what, p.peek().Text))
}

func (p *witParser) atPunct(source string) bool {
	token := p.peek()
	return token.Kind == lex.TokenPunct && token.Text == source
}

func (p *witParser) punctAt(
	offset int,
	source string,
) bool {
	token := p.peekAt(offset)
	return token.Kind == lex.TokenPunct && token.Text == source
}

func (p *witParser) acceptPunct(source string) bool {
	if !p.atPunct(source) {
		return false
	}
	p.next()
	return true
}

func (p *witParser) expectPunct(source string) {
	if !p.acceptPunct(source) {
		p.failExpected(source)
	}
}

func (p *witParser) atKeyword(source string) bool {
	token := p.peek()
	return token.Kind == lex.TokenIdent && !token.Escaped && token.Text == source
}

func (p *witParser) acceptKeyword(source string) bool {
	if !p.atKeyword(source) {
		return false
	}
	p.next()
	return true
}

func (p *witParser) expectKeyword(source string) {
	if !p.acceptKeyword(source) {
		p.failExpected(source)
	}
}

func (p *witParser) expectName() string {
	token := p.peek()
	if token.Kind != lex.TokenIdent {
		p.failExpected(witWhatName)
		return ""
	}
	p.next()
	return token.Text
}

func (p *witParser) expectWord() string {
	token := p.peek()
	if token.Kind != lex.TokenWord {
		p.failExpected(witWhatWord)
		return ""
	}
	p.next()
	return token.Text
}

func (p *witParser) skipAnnotations() {
	for p.acceptPunct(ident.PunctAt) {
		p.expectName()
		if p.acceptPunct(ident.PunctOpenParen) {
			p.skipParenthesised()
		}
	}
}

func (p *witParser) skipParenthesised() {
	depth := 1
	for depth > 0 && !p.failed() {
		token := p.next()
		if token.Kind == lex.TokenEnd {
			p.failExpected(ident.PunctCloseParen)
		}
		if token.Kind == lex.TokenPunct && token.Text == ident.PunctOpenParen {
			depth++
		}
		if token.Kind == lex.TokenPunct && token.Text == ident.PunctCloseParen {
			depth--
		}
	}
}
