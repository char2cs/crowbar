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

type parser struct {
	file   string
	tokens []lex.Token
	pos    int
	err    error
	pkg    *contract.Package
}

func (p *parser) peek() lex.Token {
	return p.tokens[p.pos]
}

func (p *parser) peekAt(offset int) lex.Token {
	return p.tokens[min(p.pos+offset, len(p.tokens)-1)]
}

func (p *parser) next() lex.Token {
	token := p.tokens[p.pos]
	if token.Kind != lex.TokenEnd {
		p.pos++
	}
	return token
}

func (p *parser) failed() bool {
	return p.err != nil
}

func (p *parser) fail(message string) {
	if p.err == nil {
		p.err = &fault.SyntaxError{File: p.file, Line: p.peek().Line, Message: message}
	}
}

func (p *parser) failExpected(what string) {
	p.fail(fmt.Sprintf(witExpectedKind, what, p.peek().Text))
}

func (p *parser) atPunct(source string) bool {
	token := p.peek()
	return token.Kind == lex.TokenPunct && token.Text == source
}

func (p *parser) punctAt(
	offset int,
	source string,
) bool {
	token := p.peekAt(offset)
	return token.Kind == lex.TokenPunct && token.Text == source
}

func (p *parser) acceptPunct(source string) bool {
	if !p.atPunct(source) {
		return false
	}
	p.next()
	return true
}

func (p *parser) expectPunct(source string) {
	if !p.acceptPunct(source) {
		p.failExpected(source)
	}
}

func (p *parser) atKeyword(source string) bool {
	token := p.peek()
	return token.Kind == lex.TokenIdent && !token.Escaped && token.Text == source
}

func (p *parser) acceptKeyword(source string) bool {
	if !p.atKeyword(source) {
		return false
	}
	p.next()
	return true
}

func (p *parser) expectKeyword(source string) {
	if !p.acceptKeyword(source) {
		p.failExpected(source)
	}
}

func (p *parser) expectName() string {
	token := p.peek()
	if token.Kind != lex.TokenIdent {
		p.failExpected(witWhatName)
		return ""
	}
	p.next()
	return token.Text
}

func (p *parser) expectWord() string {
	token := p.peek()
	if token.Kind != lex.TokenWord {
		p.failExpected(witWhatWord)
		return ""
	}
	p.next()
	return token.Text
}

func (p *parser) skipAnnotations() {
	for p.acceptPunct(ident.PunctAt) {
		p.expectName()
		if p.acceptPunct(ident.PunctOpenParen) {
			p.skipParenthesised()
		}
	}
}

func (p *parser) skipParenthesised() {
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
