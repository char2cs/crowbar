package main

import "fmt"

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
	tokens []witToken
	pos    int
	err    error
	pkg    *WitPackage
}

func parseWitFile(
	file string,
	src string,
) (
	pkg *WitPackage,
	err error,
) {
	tokens, err := newWitLexer(file, src).tokens()
	if err != nil {
		return nil, err
	}
	p := &witParser{file: file, tokens: tokens, pkg: &WitPackage{}}
	p.parseFile()
	if p.err != nil {
		return nil, p.err
	}
	return p.pkg, nil
}

func (p *witParser) peek() witToken {
	return p.tokens[p.pos]
}

func (p *witParser) peekAt(offset int) witToken {
	return p.tokens[min(p.pos+offset, len(p.tokens)-1)]
}

func (p *witParser) next() witToken {
	token := p.tokens[p.pos]
	if token.Kind != witTokenEnd {
		p.pos++
	}
	return token
}

func (p *witParser) failed() bool {
	return p.err != nil
}

func (p *witParser) fail(message string) {
	if p.err == nil {
		p.err = &WitSyntaxError{File: p.file, Line: p.peek().Line, Message: message}
	}
}

func (p *witParser) failExpected(what string) {
	p.fail(fmt.Sprintf(witExpectedKind, what, p.peek().Text))
}

func (p *witParser) atPunct(text string) bool {
	token := p.peek()
	return token.Kind == witTokenPunct && token.Text == text
}

func (p *witParser) punctAt(
	offset int,
	text string,
) bool {
	token := p.peekAt(offset)
	return token.Kind == witTokenPunct && token.Text == text
}

func (p *witParser) acceptPunct(text string) bool {
	if !p.atPunct(text) {
		return false
	}
	p.next()
	return true
}

func (p *witParser) expectPunct(text string) {
	if !p.acceptPunct(text) {
		p.failExpected(text)
	}
}

func (p *witParser) atKeyword(text string) bool {
	token := p.peek()
	return token.Kind == witTokenIdent && !token.Escaped && token.Text == text
}

func (p *witParser) acceptKeyword(text string) bool {
	if !p.atKeyword(text) {
		return false
	}
	p.next()
	return true
}

func (p *witParser) expectKeyword(text string) {
	if !p.acceptKeyword(text) {
		p.failExpected(text)
	}
}

func (p *witParser) expectName() string {
	token := p.peek()
	if token.Kind != witTokenIdent {
		p.failExpected(witWhatName)
		return ""
	}
	p.next()
	return token.Text
}

func (p *witParser) expectWord() string {
	token := p.peek()
	if token.Kind != witTokenWord {
		p.failExpected(witWhatWord)
		return ""
	}
	p.next()
	return token.Text
}

func (p *witParser) skipAnnotations() {
	for p.acceptPunct(witPunctAt) {
		p.expectName()
		if p.acceptPunct(witPunctOpenParen) {
			p.skipParenthesised()
		}
	}
}

func (p *witParser) skipParenthesised() {
	depth := 1
	for depth > 0 && !p.failed() {
		token := p.next()
		if token.Kind == witTokenEnd {
			p.failExpected(witPunctCloseParen)
		}
		if token.Kind == witTokenPunct && token.Text == witPunctOpenParen {
			depth++
		}
		if token.Kind == witTokenPunct && token.Text == witPunctCloseParen {
			depth--
		}
	}
}

func (p *witParser) parseFile() {
	p.skipAnnotations()
	p.expectKeyword(witKeywordPackage)
	p.pkg.ID = p.parsePackageID()
	p.expectPunct(witPunctSemicolon)
	for p.peek().Kind != witTokenEnd && !p.failed() {
		p.parseDeclaration()
	}
}

func (p *witParser) parsePackageID() (id WitPackageID) {
	id.Namespace = p.expectName()
	p.expectPunct(witPunctColon)
	id.Name = p.expectName()
	if p.acceptPunct(witPunctAt) {
		id.Version = p.expectWord()
	}
	return id
}

func (p *witParser) parseDeclaration() {
	p.skipAnnotations()
	if p.acceptKeyword(witKeywordInterface) {
		p.parseInterface()
		return
	}
	if p.acceptKeyword(witKeywordWorld) {
		p.parseWorld()
		return
	}
	p.failExpected(witWhatDeclaration)
}

func (p *witParser) parseInterface() {
	name := p.expectName()
	iface := &WitInterface{ID: p.pkg.ID.Qualify(name), Name: name, Package: p.pkg.ID}
	p.expectPunct(witPunctOpenBrace)
	for !p.atPunct(witPunctCloseBrace) && !p.failed() {
		p.parseInterfaceItem(iface)
	}
	p.expectPunct(witPunctCloseBrace)
	p.pkg.Interfaces = append(p.pkg.Interfaces, iface)
}

func (p *witParser) parseInterfaceItem(iface *WitInterface) {
	p.skipAnnotations()
	if p.punctAt(1, witPunctColon) {
		iface.Funcs = append(iface.Funcs, p.parseNamedFunc(WitFuncFree))
		return
	}
	if p.acceptKeyword(witKeywordUse) {
		iface.Uses = append(iface.Uses, p.parseUse()...)
		return
	}
	definition := p.parseDefinition(iface)
	if definition != nil {
		iface.Types = append(iface.Types, definition)
	}
}

func (p *witParser) parseDefinition(iface *WitInterface) (definition *WitType) {
	token := p.next()
	kind, known := witDefinitionKind(token.Text)
	isKeyword := token.Kind == witTokenIdent && !token.Escaped
	if !isKeyword || !known {
		p.fail(fmt.Sprintf(witUnsupportedItem, token.Text))
		return nil
	}
	definition = &WitType{Kind: kind, Name: p.expectName(), Interface: iface}
	p.parseDefinitionBody(definition)
	return definition
}

func (p *witParser) parseDefinitionBody(definition *WitType) {
	switch definition.Kind {
	case WitKindAlias:
		p.expectPunct(witPunctEquals)
		definition.Elem = p.parseType()
		p.expectPunct(witPunctSemicolon)
	case WitKindRecord:
		definition.Fields = p.parseFields()
	case WitKindVariant:
		definition.Cases = p.parseCases()
	case WitKindResource:
		p.parseResourceBody(definition)
	case WitKindEnum, WitKindFlags:
		definition.Labels = p.parseLabels()
	case WitKindPrimitive, WitKindNamed, WitKindList, WitKindOption, WitKindResult, WitKindTuple, WitKindOwn, WitKindBorrow:
		p.fail(fmt.Sprintf(witUnsupportedItem, definition.Name))
	}
}

func (p *witParser) parseFields() (fields []WitNamed) {
	p.expectPunct(witPunctOpenBrace)
	for !p.atPunct(witPunctCloseBrace) && !p.failed() {
		name := p.expectName()
		p.expectPunct(witPunctColon)
		fields = append(fields, WitNamed{Name: name, Type: p.parseType()})
		p.acceptPunct(witPunctComma)
	}
	p.expectPunct(witPunctCloseBrace)
	return fields
}

func (p *witParser) parseCases() (cases []WitCase) {
	p.expectPunct(witPunctOpenBrace)
	for !p.atPunct(witPunctCloseBrace) && !p.failed() {
		current := WitCase{Name: p.expectName()}
		if p.acceptPunct(witPunctOpenParen) {
			current.Payload = p.parseType()
			p.expectPunct(witPunctCloseParen)
		}
		cases = append(cases, current)
		p.acceptPunct(witPunctComma)
	}
	p.expectPunct(witPunctCloseBrace)
	return cases
}

func (p *witParser) parseLabels() (labels []string) {
	p.expectPunct(witPunctOpenBrace)
	for !p.atPunct(witPunctCloseBrace) && !p.failed() {
		labels = append(labels, p.expectName())
		p.acceptPunct(witPunctComma)
	}
	p.expectPunct(witPunctCloseBrace)
	return labels
}

func (p *witParser) parseResourceBody(resource *WitType) {
	if p.acceptPunct(witPunctSemicolon) {
		return
	}
	p.expectPunct(witPunctOpenBrace)
	for !p.atPunct(witPunctCloseBrace) && !p.failed() {
		p.skipAnnotations()
		method := p.parseResourceMember()
		method.Resource = resource
		p.completeConstructor(method)
		resource.Methods = append(resource.Methods, method)
	}
	p.expectPunct(witPunctCloseBrace)
}

func (p *witParser) parseResourceMember() *WitFunc {
	if !p.atKeyword(witKeywordConstructor) || !p.punctAt(1, witPunctOpenParen) {
		return p.parseNamedFunc(WitFuncMethod)
	}
	p.next()
	return p.parseSignature(witKeywordConstructor, WitFuncConstructor)
}

func (p *witParser) parseNamedFunc(kind WitFuncKind) *WitFunc {
	name := p.expectName()
	p.expectPunct(witPunctColon)
	if kind == WitFuncMethod && p.acceptKeyword(witKeywordStatic) {
		kind = WitFuncStatic
	}
	p.expectKeyword(witKeywordFunc)
	return p.parseSignature(name, kind)
}

func (p *witParser) parseSignature(
	name string,
	kind WitFuncKind,
) (function *WitFunc) {
	function = &WitFunc{Name: name, Kind: kind}
	p.expectPunct(witPunctOpenParen)
	for !p.atPunct(witPunctCloseParen) && !p.failed() {
		paramName := p.expectName()
		p.expectPunct(witPunctColon)
		function.Params = append(function.Params, WitNamed{Name: paramName, Type: p.parseType()})
		p.acceptPunct(witPunctComma)
	}
	p.expectPunct(witPunctCloseParen)
	if p.peek().Kind == witTokenArrow {
		p.next()
		function.Result = p.parseResultType()
	}
	p.expectPunct(witPunctSemicolon)
	return function
}

func (p *witParser) parseResultType() *WitType {
	if p.atPunct(witPunctOpenParen) {
		p.fail(witNamedResults)
		return nil
	}
	return p.parseType()
}

func (p *witParser) parseUse() (uses []WitUse) {
	ref := p.parseInterfaceRef()
	p.expectPunct(witPunctDot)
	p.expectPunct(witPunctOpenBrace)
	for !p.atPunct(witPunctCloseBrace) && !p.failed() {
		current := WitUse{Ref: ref, Name: p.expectName()}
		if p.acceptKeyword(witKeywordAs) {
			current.Alias = p.expectName()
		}
		uses = append(uses, current)
		p.acceptPunct(witPunctComma)
	}
	p.expectPunct(witPunctCloseBrace)
	p.expectPunct(witPunctSemicolon)
	return uses
}

func (p *witParser) parseInterfaceRef() (ref WitInterfaceRef) {
	first := p.expectName()
	ref.Name = first
	if p.acceptPunct(witPunctColon) {
		ref.Namespace = first
		ref.Package = p.expectName()
		p.expectPunct(witPathSeparator)
		ref.Name = p.expectName()
	}
	if p.acceptPunct(witPunctAt) {
		ref.Version = p.expectWord()
	}
	return ref
}

func (p *witParser) parseWorld() {
	name := p.expectName()
	world := &WitWorld{ID: p.pkg.ID.Qualify(name), Name: name, Package: p.pkg.ID}
	p.expectPunct(witPunctOpenBrace)
	for !p.atPunct(witPunctCloseBrace) && !p.failed() {
		p.parseWorldItem(world)
	}
	p.expectPunct(witPunctCloseBrace)
	p.pkg.Worlds = append(p.pkg.Worlds, world)
}

func (p *witParser) parseWorldItem(world *WitWorld) {
	p.skipAnnotations()
	token := p.next()
	isImport := token.Kind == witTokenIdent && token.Text == witKeywordImport
	isExport := token.Kind == witTokenIdent && token.Text == witKeywordExport
	if !isImport && !isExport {
		p.fail(fmt.Sprintf(witUnsupportedWorld, token.Text))
		return
	}
	ref := p.parseInterfaceRef()
	p.expectPunct(witPunctSemicolon)
	if isImport {
		world.ImportRefs = append(world.ImportRefs, ref)
		return
	}
	world.ExportRefs = append(world.ExportRefs, ref)
}

func (p *witParser) parseType() *WitType {
	token := p.next()
	if token.Kind != witTokenIdent {
		p.fail(fmt.Sprintf(witExpectedKind, witWhatType, token.Text))
		return nil
	}
	if token.Escaped {
		return &WitType{Kind: WitKindNamed, Name: token.Text}
	}
	if isWitPrimitive(token.Text) {
		return &WitType{Kind: WitKindPrimitive, Name: token.Text}
	}
	return p.parseTypeKeyword(token.Text)
}

func (p *witParser) parseTypeKeyword(text string) *WitType {
	switch text {
	case witKeywordList:
		return p.parseWrapper(WitKindList)
	case witKeywordOption:
		return p.parseWrapper(WitKindOption)
	case witKeywordOwn:
		return p.parseWrapper(WitKindOwn)
	case witKeywordBorrow:
		return p.parseWrapper(WitKindBorrow)
	case witKeywordResult:
		return p.parseResult()
	case witKeywordTuple:
		return p.parseTuple()
	}
	return &WitType{Kind: WitKindNamed, Name: text}
}

func (p *witParser) parseWrapper(kind WitKind) *WitType {
	p.expectPunct(witPunctOpenAngle)
	elem := p.parseType()
	p.expectPunct(witPunctCloseAngle)
	return &WitType{Kind: kind, Elem: elem}
}

func (p *witParser) parseResult() (result *WitType) {
	result = &WitType{Kind: WitKindResult}
	if !p.acceptPunct(witPunctOpenAngle) {
		return result
	}
	result.Ok = p.parseResultSide()
	if p.acceptPunct(witPunctComma) {
		result.Err = p.parseResultSide()
	}
	p.expectPunct(witPunctCloseAngle)
	return result
}

func (p *witParser) parseResultSide() *WitType {
	token := p.peek()
	if token.Kind == witTokenIdent && token.Text == witPlaceholder {
		p.next()
		return nil
	}
	return p.parseType()
}

func (p *witParser) parseTuple() (tuple *WitType) {
	tuple = &WitType{Kind: WitKindTuple}
	p.expectPunct(witPunctOpenAngle)
	for !p.atPunct(witPunctCloseAngle) && !p.failed() {
		tuple.Elems = append(tuple.Elems, p.parseType())
		p.acceptPunct(witPunctComma)
	}
	p.expectPunct(witPunctCloseAngle)
	return tuple
}

func witDefinitionKind(keyword string) (
	kind WitKind,
	known bool,
) {
	switch keyword {
	case witKeywordType:
		return WitKindAlias, true
	case witKeywordRecord:
		return WitKindRecord, true
	case witKeywordVariant:
		return WitKindVariant, true
	case witKeywordEnum:
		return WitKindEnum, true
	case witKeywordFlags:
		return WitKindFlags, true
	case witKeywordResource:
		return WitKindResource, true
	}
	return WitKindPrimitive, false
}

func isWitPrimitive(name string) bool {
	switch name {
	case "bool", "u8", "u16", "u32", "u64", "s8", "s16", "s32", "s64", "f32", "f64", "char", "string":
		return true
	}
	return false
}

func (p *witParser) completeConstructor(method *WitFunc) {
	if method.Kind == WitFuncConstructor && method.Result == nil {
		method.Result = &WitType{Kind: WitKindNamed, Name: method.Resource.Name}
	}
}
