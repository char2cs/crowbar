package parse

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/lex"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/model"
)

func (p *parser) parseType() *model.Type {
	token := p.next()
	if token.Kind != lex.TokenIdent {
		p.fail(fmt.Sprintf(witExpectedKind, witWhatType, token.Text))
		return nil
	}
	if token.Escaped {
		return &model.Type{Kind: model.KindNamed, Name: token.Text}
	}
	if isWitPrimitive(token.Text) {
		return &model.Type{Kind: model.KindPrimitive, Name: token.Text}
	}
	return p.parseTypeKeyword(token.Text)
}

func (p *parser) parseTypeKeyword(text string) *model.Type {
	switch text {
	case lex.KeywordList:
		return p.parseWrapper(model.KindList)
	case lex.KeywordOption:
		return p.parseWrapper(model.KindOption)
	case lex.KeywordOwn:
		return p.parseWrapper(model.KindOwn)
	case lex.KeywordBorrow:
		return p.parseWrapper(model.KindBorrow)
	case lex.KeywordResult:
		return p.parseResult()
	case lex.KeywordTuple:
		return p.parseTuple()
	}
	return &model.Type{Kind: model.KindNamed, Name: text}
}

func (p *parser) parseWrapper(kind model.Kind) *model.Type {
	p.expectPunct(lex.PunctOpenAngle)
	elem := p.parseType()
	p.expectPunct(lex.PunctCloseAngle)
	return &model.Type{Kind: kind, Elem: elem}
}

func (p *parser) parseResult() (result *model.Type) {
	result = &model.Type{Kind: model.KindResult}
	if !p.acceptPunct(lex.PunctOpenAngle) {
		return result
	}
	result.Ok = p.parseResultSide()
	if p.acceptPunct(lex.PunctComma) {
		result.Err = p.parseResultSide()
	}
	p.expectPunct(lex.PunctCloseAngle)
	return result
}

func (p *parser) parseResultSide() *model.Type {
	token := p.peek()
	if token.Kind == lex.TokenIdent && token.Text == lex.Placeholder {
		p.next()
		return nil
	}
	return p.parseType()
}

func (p *parser) parseTuple() (tuple *model.Type) {
	tuple = &model.Type{Kind: model.KindTuple}
	p.expectPunct(lex.PunctOpenAngle)
	for !p.atPunct(lex.PunctCloseAngle) && !p.failed() {
		tuple.Elems = append(tuple.Elems, p.parseType())
		p.acceptPunct(lex.PunctComma)
	}
	p.expectPunct(lex.PunctCloseAngle)
	return tuple
}

func isWitPrimitive(name string) bool {
	switch name {
	case "bool", "u8", "u16", "u32", "u64", "s8", "s16", "s32", "s64", "f32", "f64", "char", "string":
		return true
	}
	return false
}
