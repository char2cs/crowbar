package parse

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/lex"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/model"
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
	pkg    *model.Package
}

func File(
	file string,
	src string,
) (
	pkg *model.Package,
	err error,
) {
	tokens, err := lex.NewScanner(file, src).Tokens()
	if err != nil {
		return nil, err
	}
	p := &parser{file: file, tokens: tokens, pkg: &model.Package{}}
	p.parseFile()
	if p.err != nil {
		return nil, p.err
	}
	return p.pkg, nil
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
		p.err = &lex.SyntaxError{File: p.file, Line: p.peek().Line, Message: message}
	}
}

func (p *parser) failExpected(what string) {
	p.fail(fmt.Sprintf(witExpectedKind, what, p.peek().Text))
}

func (p *parser) atPunct(text string) bool {
	token := p.peek()
	return token.Kind == lex.TokenPunct && token.Text == text
}

func (p *parser) punctAt(
	offset int,
	text string,
) bool {
	token := p.peekAt(offset)
	return token.Kind == lex.TokenPunct && token.Text == text
}

func (p *parser) acceptPunct(text string) bool {
	if !p.atPunct(text) {
		return false
	}
	p.next()
	return true
}

func (p *parser) expectPunct(text string) {
	if !p.acceptPunct(text) {
		p.failExpected(text)
	}
}

func (p *parser) atKeyword(text string) bool {
	token := p.peek()
	return token.Kind == lex.TokenIdent && !token.Escaped && token.Text == text
}

func (p *parser) acceptKeyword(text string) bool {
	if !p.atKeyword(text) {
		return false
	}
	p.next()
	return true
}

func (p *parser) expectKeyword(text string) {
	if !p.acceptKeyword(text) {
		p.failExpected(text)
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
	for p.acceptPunct(lex.PunctAt) {
		p.expectName()
		if p.acceptPunct(lex.PunctOpenParen) {
			p.skipParenthesised()
		}
	}
}

func (p *parser) skipParenthesised() {
	depth := 1
	for depth > 0 && !p.failed() {
		token := p.next()
		if token.Kind == lex.TokenEnd {
			p.failExpected(lex.PunctCloseParen)
		}
		if token.Kind == lex.TokenPunct && token.Text == lex.PunctOpenParen {
			depth++
		}
		if token.Kind == lex.TokenPunct && token.Text == lex.PunctCloseParen {
			depth--
		}
	}
}
