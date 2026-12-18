package parse

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/ident"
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

func isWitPrimitive(name string) bool {
	switch name {
	case "bool", "u8", "u16", "u32", "u64", "s8", "s16", "s32", "s64", "f32", "f64", "char", "string":
		return true
	}
	return false
}

func (p *parser) completeConstructor(method *model.Func) {
	if method.Kind == model.FuncConstructor && method.Result == nil {
		method.Result = &model.Type{Kind: model.KindNamed, Name: method.Resource.Name}
	}
}
