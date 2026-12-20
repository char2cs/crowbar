package parse

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/contract"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/ident"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/kind"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/lex"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

func (p *witParser) parseFile() {
	p.skipAnnotations()
	p.expectKeyword(ident.KeywordPackage)
	p.pkg.ID = p.parsePackageID()
	p.expectPunct(ident.PunctSemicolon)
	for p.peek().Kind != lex.TokenEnd && !p.failed() {
		p.parseDeclaration()
	}
}

func (p *witParser) parsePackageID() (id ident.PackageID) {
	id.Namespace = p.expectName()
	p.expectPunct(ident.PunctColon)
	id.Name = p.expectName()
	if p.acceptPunct(ident.PunctAt) {
		id.Version = p.expectWord()
	}
	return id
}

func (p *witParser) parseDeclaration() {
	p.skipAnnotations()
	if p.acceptKeyword(ident.KeywordInterface) {
		p.parseInterface()
		return
	}
	if p.acceptKeyword(ident.KeywordWorld) {
		p.parseWorld()
		return
	}
	p.failExpected(witWhatDeclaration)
}

func (p *witParser) parseInterface() {
	name := p.expectName()
	iface := &model.Interface{ID: p.pkg.ID.Qualify(name), Name: name, Package: p.pkg.ID}
	p.expectPunct(ident.PunctOpenBrace)
	for !p.atPunct(ident.PunctCloseBrace) && !p.failed() {
		p.parseInterfaceItem(iface)
	}
	p.expectPunct(ident.PunctCloseBrace)
	p.pkg.Interfaces = append(p.pkg.Interfaces, iface)
}

func (p *witParser) parseInterfaceItem(iface *model.Interface) {
	p.skipAnnotations()
	if p.punctAt(1, ident.PunctColon) {
		iface.Funcs = append(iface.Funcs, p.parseNamedFunc(kind.Free))
		return
	}
	if p.acceptKeyword(ident.KeywordUse) {
		iface.Uses = append(iface.Uses, p.parseUse()...)
		return
	}
	definition := p.parseDefinition(iface)
	if definition != nil {
		iface.Types = append(iface.Types, definition)
	}
}

func (p *witParser) parseDefinition(iface *model.Interface) (definition *model.Type) {
	token := p.next()
	form, known := witDefinitionKind(token.Text)
	isKeyword := token.Kind == lex.TokenIdent && !token.Escaped
	if !isKeyword || !known {
		p.fail(fmt.Sprintf(witUnsupportedItem, token.Text))
		return nil
	}
	definition = &model.Type{Kind: form, Name: p.expectName(), Interface: iface}
	p.parseDefinitionBody(definition)
	return definition
}

func (p *witParser) parseDefinitionBody(definition *model.Type) {
	switch definition.Kind {
	case kind.Alias:
		p.expectPunct(ident.PunctEquals)
		definition.Elem = p.parseType()
		p.expectPunct(ident.PunctSemicolon)
	case kind.Record:
		definition.Fields = p.parseFields()
	case kind.Variant:
		definition.Cases = p.parseCases()
	case kind.Resource:
		p.parseResourceBody(definition)
	case kind.Enum, kind.Flags:
		definition.Labels = p.parseLabels()
	case kind.Primitive, kind.Named, kind.List, kind.Option, kind.Result, kind.Tuple, kind.Own, kind.Borrow:
		p.fail(fmt.Sprintf(witUnsupportedItem, definition.Name))
	}
}

func (p *witParser) parseFields() (fields []model.Named) {
	p.expectPunct(ident.PunctOpenBrace)
	for !p.atPunct(ident.PunctCloseBrace) && !p.failed() {
		name := p.expectName()
		p.expectPunct(ident.PunctColon)
		fields = append(fields, model.Named{Name: name, Type: p.parseType()})
		p.acceptPunct(ident.PunctComma)
	}
	p.expectPunct(ident.PunctCloseBrace)
	return fields
}

func (p *witParser) parseCases() (cases []model.Case) {
	p.expectPunct(ident.PunctOpenBrace)
	for !p.atPunct(ident.PunctCloseBrace) && !p.failed() {
		current := model.Case{Name: p.expectName()}
		if p.acceptPunct(ident.PunctOpenParen) {
			current.Payload = p.parseType()
			p.expectPunct(ident.PunctCloseParen)
		}
		cases = append(cases, current)
		p.acceptPunct(ident.PunctComma)
	}
	p.expectPunct(ident.PunctCloseBrace)
	return cases
}

func (p *witParser) parseLabels() (labels []string) {
	p.expectPunct(ident.PunctOpenBrace)
	for !p.atPunct(ident.PunctCloseBrace) && !p.failed() {
		labels = append(labels, p.expectName())
		p.acceptPunct(ident.PunctComma)
	}
	p.expectPunct(ident.PunctCloseBrace)
	return labels
}

func (p *witParser) parseResourceBody(resource *model.Type) {
	if p.acceptPunct(ident.PunctSemicolon) {
		return
	}
	p.expectPunct(ident.PunctOpenBrace)
	for !p.atPunct(ident.PunctCloseBrace) && !p.failed() {
		p.skipAnnotations()
		method := p.parseResourceMember()
		method.Resource = resource
		p.completeConstructor(method)
		resource.Methods = append(resource.Methods, method)
	}
	p.expectPunct(ident.PunctCloseBrace)
}

func (p *witParser) parseResourceMember() *model.Func {
	if !p.atKeyword(ident.KeywordConstructor) || !p.punctAt(1, ident.PunctOpenParen) {
		return p.parseNamedFunc(kind.Method)
	}
	p.next()
	return p.parseSignature(ident.KeywordConstructor, kind.Constructor)
}

func (p *witParser) parseNamedFunc(form kind.Func) *model.Func {
	name := p.expectName()
	p.expectPunct(ident.PunctColon)
	if form == kind.Method && p.acceptKeyword(ident.KeywordStatic) {
		form = kind.Static
	}
	p.expectKeyword(ident.KeywordFunc)
	return p.parseSignature(name, form)
}

func (p *witParser) parseSignature(
	name string,
	form kind.Func,
) (function *model.Func) {
	function = &model.Func{Name: name, Kind: form}
	p.expectPunct(ident.PunctOpenParen)
	for !p.atPunct(ident.PunctCloseParen) && !p.failed() {
		paramName := p.expectName()
		p.expectPunct(ident.PunctColon)
		function.Params = append(function.Params, model.Named{Name: paramName, Type: p.parseType()})
		p.acceptPunct(ident.PunctComma)
	}
	p.expectPunct(ident.PunctCloseParen)
	if p.peek().Kind == lex.TokenArrow {
		p.next()
		function.Result = p.parseResultType()
	}
	p.expectPunct(ident.PunctSemicolon)
	return function
}

func (p *witParser) parseResultType() *model.Type {
	if p.atPunct(ident.PunctOpenParen) {
		p.fail(witNamedResults)
		return nil
	}
	return p.parseType()
}

func (p *witParser) parseUse() (uses []model.Use) {
	ref := p.parseInterfaceRef()
	p.expectPunct(ident.PunctDot)
	p.expectPunct(ident.PunctOpenBrace)
	for !p.atPunct(ident.PunctCloseBrace) && !p.failed() {
		current := model.Use{Ref: ref, Name: p.expectName()}
		if p.acceptKeyword(ident.KeywordAs) {
			current.Alias = p.expectName()
		}
		uses = append(uses, current)
		p.acceptPunct(ident.PunctComma)
	}
	p.expectPunct(ident.PunctCloseBrace)
	p.expectPunct(ident.PunctSemicolon)
	return uses
}

func (p *witParser) parseInterfaceRef() (ref ident.InterfaceRef) {
	first := p.expectName()
	ref.Name = first
	if p.acceptPunct(ident.PunctColon) {
		ref.Namespace = first
		ref.Package = p.expectName()
		p.expectPunct(ident.PathSeparator)
		ref.Name = p.expectName()
	}
	if p.acceptPunct(ident.PunctAt) {
		ref.Version = p.expectWord()
	}
	return ref
}

func (p *witParser) parseWorld() {
	name := p.expectName()
	world := &contract.World{ID: p.pkg.ID.Qualify(name), Name: name, Package: p.pkg.ID}
	p.expectPunct(ident.PunctOpenBrace)
	for !p.atPunct(ident.PunctCloseBrace) && !p.failed() {
		p.parseWorldItem(world)
	}
	p.expectPunct(ident.PunctCloseBrace)
	p.pkg.Worlds = append(p.pkg.Worlds, world)
}

func (p *witParser) parseWorldItem(world *contract.World) {
	p.skipAnnotations()
	token := p.next()
	isImport := token.Kind == lex.TokenIdent && token.Text == ident.KeywordImport
	isExport := token.Kind == lex.TokenIdent && token.Text == ident.KeywordExport
	if !isImport && !isExport {
		p.fail(fmt.Sprintf(witUnsupportedWorld, token.Text))
		return
	}
	ref := p.parseInterfaceRef()
	p.expectPunct(ident.PunctSemicolon)
	if isImport {
		world.ImportRefs = append(world.ImportRefs, ref)
		return
	}
	world.ExportRefs = append(world.ExportRefs, ref)
}

func witDefinitionKind(keyword string) (
	form kind.Kind,
	known bool,
) {
	switch keyword {
	case ident.KeywordType:
		return kind.Alias, true
	case ident.KeywordRecord:
		return kind.Record, true
	case ident.KeywordVariant:
		return kind.Variant, true
	case ident.KeywordEnum:
		return kind.Enum, true
	case ident.KeywordFlags:
		return kind.Flags, true
	case ident.KeywordResource:
		return kind.Resource, true
	}
	return kind.Primitive, false
}

func (p *witParser) completeConstructor(method *model.Func) {
	if method.Kind == kind.Constructor && method.Result == nil {
		method.Result = &model.Type{Kind: kind.Named, Name: method.Resource.Name}
	}
}
