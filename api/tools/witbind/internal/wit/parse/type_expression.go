package parse

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/ident"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/kind"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/lex"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

func (p *witParser) parseType() *model.Type {
	token := p.next()
	if token.Kind != lex.TokenIdent {
		p.fail(fmt.Sprintf(witExpectedKind, witWhatType, token.Text))
		return nil
	}
	if token.Escaped {
		return &model.Type{Kind: kind.Named, Name: token.Text}
	}
	if isWitPrimitive(token.Text) {
		return &model.Type{Kind: kind.Primitive, Name: token.Text}
	}
	return p.parseTypeKeyword(token.Text)
}

func (p *witParser) parseTypeKeyword(source string) *model.Type {
	switch source {
	case ident.KeywordList:
		return p.parseWrapper(kind.List)
	case ident.KeywordOption:
		return p.parseWrapper(kind.Option)
	case ident.KeywordOwn:
		return p.parseWrapper(kind.Own)
	case ident.KeywordBorrow:
		return p.parseWrapper(kind.Borrow)
	case ident.KeywordResult:
		return p.parseResult()
	case ident.KeywordTuple:
		return p.parseTuple()
	}
	return &model.Type{Kind: kind.Named, Name: source}
}

func (p *witParser) parseWrapper(form kind.Kind) *model.Type {
	p.expectPunct(ident.PunctOpenAngle)
	elem := p.parseType()
	p.expectPunct(ident.PunctCloseAngle)
	return &model.Type{Kind: form, Elem: elem}
}

func (p *witParser) parseResult() (result *model.Type) {
	result = &model.Type{Kind: kind.Result}
	if !p.acceptPunct(ident.PunctOpenAngle) {
		return result
	}
	result.Ok = p.parseResultSide()
	if p.acceptPunct(ident.PunctComma) {
		result.Err = p.parseResultSide()
	}
	p.expectPunct(ident.PunctCloseAngle)
	return result
}

func (p *witParser) parseResultSide() *model.Type {
	token := p.peek()
	if token.Kind == lex.TokenIdent && token.Text == ident.Placeholder {
		p.next()
		return nil
	}
	return p.parseType()
}

func (p *witParser) parseTuple() (tuple *model.Type) {
	tuple = &model.Type{Kind: kind.Tuple}
	p.expectPunct(ident.PunctOpenAngle)
	for !p.atPunct(ident.PunctCloseAngle) && !p.failed() {
		tuple.Elems = append(tuple.Elems, p.parseType())
		p.acceptPunct(ident.PunctComma)
	}
	p.expectPunct(ident.PunctCloseAngle)
	return tuple
}

func isWitPrimitive(name string) bool {
	switch name {
	case "bool", "u8", "u16", "u32", "u64", "s8", "s16", "s32", "s64", "f32", "f64", "char", "string":
		return true
	}
	return false
}
