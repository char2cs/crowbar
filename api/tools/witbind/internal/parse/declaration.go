package parse

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/ident"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/lex"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/model"
)

func (p *parser) parseFile() {
	p.skipAnnotations()
	p.expectKeyword(lex.KeywordPackage)
	p.pkg.ID = p.parsePackageID()
	p.expectPunct(lex.PunctSemicolon)
	for p.peek().Kind != lex.TokenEnd && !p.failed() {
		p.parseDeclaration()
	}
}

func (p *parser) parsePackageID() (id ident.PackageID) {
	id.Namespace = p.expectName()
	p.expectPunct(lex.PunctColon)
	id.Name = p.expectName()
	if p.acceptPunct(lex.PunctAt) {
		id.Version = p.expectWord()
	}
	return id
}

func (p *parser) parseDeclaration() {
	p.skipAnnotations()
	if p.acceptKeyword(lex.KeywordInterface) {
		p.parseInterface()
		return
	}
	if p.acceptKeyword(lex.KeywordWorld) {
		p.parseWorld()
		return
	}
	p.failExpected(witWhatDeclaration)
}

func (p *parser) parseInterface() {
	name := p.expectName()
	iface := &model.Interface{ID: p.pkg.ID.Qualify(name), Name: name, Package: p.pkg}
	p.expectPunct(lex.PunctOpenBrace)
	for !p.atPunct(lex.PunctCloseBrace) && !p.failed() {
		p.parseInterfaceItem(iface)
	}
	p.expectPunct(lex.PunctCloseBrace)
	p.pkg.Interfaces = append(p.pkg.Interfaces, iface)
}

func (p *parser) parseInterfaceItem(iface *model.Interface) {
	p.skipAnnotations()
	if p.punctAt(1, lex.PunctColon) {
		iface.Funcs = append(iface.Funcs, p.parseNamedFunc(model.FuncFree))
		return
	}
	if p.acceptKeyword(lex.KeywordUse) {
		iface.Uses = append(iface.Uses, p.parseUse()...)
		return
	}
	definition := p.parseDefinition(iface)
	if definition != nil {
		iface.Types = append(iface.Types, definition)
	}
}

func (p *parser) parseDefinition(iface *model.Interface) (definition *model.Type) {
	token := p.next()
	kind, known := witDefinitionKind(token.Text)
	isKeyword := token.Kind == lex.TokenIdent && !token.Escaped
	if !isKeyword || !known {
		p.fail(fmt.Sprintf(witUnsupportedItem, token.Text))
		return nil
	}
	definition = &model.Type{Kind: kind, Name: p.expectName(), Interface: iface}
	p.parseDefinitionBody(definition)
	return definition
}

func (p *parser) parseDefinitionBody(definition *model.Type) {
	switch definition.Kind {
	case model.KindAlias:
		p.expectPunct(lex.PunctEquals)
		definition.Elem = p.parseType()
		p.expectPunct(lex.PunctSemicolon)
	case model.KindRecord:
		definition.Fields = p.parseFields()
	case model.KindVariant:
		definition.Cases = p.parseCases()
	case model.KindResource:
		p.parseResourceBody(definition)
	case model.KindEnum, model.KindFlags:
		definition.Labels = p.parseLabels()
	case model.KindPrimitive, model.KindNamed, model.KindList, model.KindOption, model.KindResult, model.KindTuple, model.KindOwn, model.KindBorrow:
		p.fail(fmt.Sprintf(witUnsupportedItem, definition.Name))
	}
}

func (p *parser) parseFields() (fields []model.Field) {
	p.expectPunct(lex.PunctOpenBrace)
	for !p.atPunct(lex.PunctCloseBrace) && !p.failed() {
		name := p.expectName()
		p.expectPunct(lex.PunctColon)
		fields = append(fields, model.Field{Name: name, Type: p.parseType()})
		p.acceptPunct(lex.PunctComma)
	}
	p.expectPunct(lex.PunctCloseBrace)
	return fields
}

func (p *parser) parseCases() (cases []model.Case) {
	p.expectPunct(lex.PunctOpenBrace)
	for !p.atPunct(lex.PunctCloseBrace) && !p.failed() {
		current := model.Case{Name: p.expectName()}
		if p.acceptPunct(lex.PunctOpenParen) {
			current.Payload = p.parseType()
			p.expectPunct(lex.PunctCloseParen)
		}
		cases = append(cases, current)
		p.acceptPunct(lex.PunctComma)
	}
	p.expectPunct(lex.PunctCloseBrace)
	return cases
}

func (p *parser) parseLabels() (labels []string) {
	p.expectPunct(lex.PunctOpenBrace)
	for !p.atPunct(lex.PunctCloseBrace) && !p.failed() {
		labels = append(labels, p.expectName())
		p.acceptPunct(lex.PunctComma)
	}
	p.expectPunct(lex.PunctCloseBrace)
	return labels
}

func (p *parser) parseResourceBody(resource *model.Type) {
	if p.acceptPunct(lex.PunctSemicolon) {
		return
	}
	p.expectPunct(lex.PunctOpenBrace)
	for !p.atPunct(lex.PunctCloseBrace) && !p.failed() {
		p.skipAnnotations()
		method := p.parseResourceMember()
		method.Resource = resource
		p.completeConstructor(method)
		resource.Methods = append(resource.Methods, method)
	}
	p.expectPunct(lex.PunctCloseBrace)
}

func (p *parser) parseResourceMember() *model.Func {
	if !p.atKeyword(lex.KeywordConstructor) || !p.punctAt(1, lex.PunctOpenParen) {
		return p.parseNamedFunc(model.FuncMethod)
	}
	p.next()
	return p.parseSignature(lex.KeywordConstructor, model.FuncConstructor)
}

func (p *parser) parseNamedFunc(kind model.FuncKind) *model.Func {
	name := p.expectName()
	p.expectPunct(lex.PunctColon)
	if kind == model.FuncMethod && p.acceptKeyword(lex.KeywordStatic) {
		kind = model.FuncStatic
	}
	p.expectKeyword(lex.KeywordFunc)
	return p.parseSignature(name, kind)
}

func (p *parser) parseSignature(
	name string,
	kind model.FuncKind,
) (function *model.Func) {
	function = &model.Func{Name: name, Kind: kind}
	p.expectPunct(lex.PunctOpenParen)
	for !p.atPunct(lex.PunctCloseParen) && !p.failed() {
		paramName := p.expectName()
		p.expectPunct(lex.PunctColon)
		function.Params = append(function.Params, model.Param{Name: paramName, Type: p.parseType()})
		p.acceptPunct(lex.PunctComma)
	}
	p.expectPunct(lex.PunctCloseParen)
	if p.peek().Kind == lex.TokenArrow {
		p.next()
		function.Result = p.parseResultType()
	}
	p.expectPunct(lex.PunctSemicolon)
	return function
}

func (p *parser) parseResultType() *model.Type {
	if p.atPunct(lex.PunctOpenParen) {
		p.fail(witNamedResults)
		return nil
	}
	return p.parseType()
}

func (p *parser) parseUse() (uses []model.Use) {
	ref := p.parseInterfaceRef()
	p.expectPunct(lex.PunctDot)
	p.expectPunct(lex.PunctOpenBrace)
	for !p.atPunct(lex.PunctCloseBrace) && !p.failed() {
		current := model.Use{Ref: ref, Name: p.expectName()}
		if p.acceptKeyword(lex.KeywordAs) {
			current.Alias = p.expectName()
		}
		uses = append(uses, current)
		p.acceptPunct(lex.PunctComma)
	}
	p.expectPunct(lex.PunctCloseBrace)
	p.expectPunct(lex.PunctSemicolon)
	return uses
}

func (p *parser) parseInterfaceRef() (ref ident.InterfaceRef) {
	first := p.expectName()
	ref.Name = first
	if p.acceptPunct(lex.PunctColon) {
		ref.Namespace = first
		ref.Package = p.expectName()
		p.expectPunct(ident.PathSeparator)
		ref.Name = p.expectName()
	}
	if p.acceptPunct(lex.PunctAt) {
		ref.Version = p.expectWord()
	}
	return ref
}

func (p *parser) parseWorld() {
	name := p.expectName()
	world := &model.World{ID: p.pkg.ID.Qualify(name), Name: name, Package: p.pkg}
	p.expectPunct(lex.PunctOpenBrace)
	for !p.atPunct(lex.PunctCloseBrace) && !p.failed() {
		p.parseWorldItem(world)
	}
	p.expectPunct(lex.PunctCloseBrace)
	p.pkg.Worlds = append(p.pkg.Worlds, world)
}

func (p *parser) parseWorldItem(world *model.World) {
	p.skipAnnotations()
	token := p.next()
	isImport := token.Kind == lex.TokenIdent && token.Text == lex.KeywordImport
	isExport := token.Kind == lex.TokenIdent && token.Text == lex.KeywordExport
	if !isImport && !isExport {
		p.fail(fmt.Sprintf(witUnsupportedWorld, token.Text))
		return
	}
	ref := p.parseInterfaceRef()
	p.expectPunct(lex.PunctSemicolon)
	if isImport {
		world.ImportRefs = append(world.ImportRefs, ref)
		return
	}
	world.ExportRefs = append(world.ExportRefs, ref)
}

func witDefinitionKind(keyword string) (
	kind model.Kind,
	known bool,
) {
	switch keyword {
	case lex.KeywordType:
		return model.KindAlias, true
	case lex.KeywordRecord:
		return model.KindRecord, true
	case lex.KeywordVariant:
		return model.KindVariant, true
	case lex.KeywordEnum:
		return model.KindEnum, true
	case lex.KeywordFlags:
		return model.KindFlags, true
	case lex.KeywordResource:
		return model.KindResource, true
	}
	return model.KindPrimitive, false
}

func (p *parser) completeConstructor(method *model.Func) {
	if method.Kind == model.FuncConstructor && method.Result == nil {
		method.Result = &model.Type{Kind: model.KindNamed, Name: method.Resource.Name}
	}
}
