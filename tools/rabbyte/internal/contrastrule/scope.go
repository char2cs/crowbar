package contrastrule

import (
	"strings"
)

const (
	lightOpen    = ":root {"
	darkOpen     = ".dark {"
	blockClose   = "}"
	tokenPrefix  = "--"
	varOpen      = "var("
	varClose     = ")"
	maxAliasHops = 16
	tokenColon   = ":"
	declEnd      = ";"
)

type scope struct {
	values map[string]string
	lines  map[string]int
	base   *scope
}

func newScope(base *scope) *scope {
	return &scope{values: map[string]string{}, lines: map[string]int{}, base: base}
}

func parseScopes(css string) (
	light *scope,
	dark *scope,
	found bool,
) {
	light = newScope(nil)
	dark = newScope(light)
	var open *scope
	for index, raw := range strings.Split(css, "\n") {
		open = advance(open, raw, light, dark)
		if open != nil {
			open.declare(raw, index+1)
		}
	}
	_, hasLight := light.values[backgroundToken]
	_, hasDark := dark.values[backgroundToken]
	return light, dark, hasLight && hasDark
}

func advance(
	open *scope,
	line string,
	light *scope,
	dark *scope,
) *scope {
	switch line {
	case lightOpen:
		return light
	case darkOpen:
		return dark
	case blockClose:
		return nil
	}
	return open
}

func (target *scope) declare(
	line string,
	number int,
) {
	text := strings.TrimSpace(line)
	name, value, found := strings.Cut(text, tokenColon)
	isDeclaration := found && strings.HasPrefix(name, tokenPrefix) && strings.HasSuffix(value, declEnd)
	if !isDeclaration {
		return
	}
	target.values[name] = strings.TrimSpace(strings.TrimSuffix(value, declEnd))
	target.lines[name] = number
}

func (target *scope) names() (names map[string]bool) {
	names = map[string]bool{}
	for scoped := target; scoped != nil; scoped = scoped.base {
		for name := range scoped.values {
			names[name] = true
		}
	}
	return names
}

func (target *scope) line(name string) int {
	for scoped := target; scoped != nil; scoped = scoped.base {
		if line, found := scoped.lines[name]; found {
			return line
		}
	}
	return 1
}

func (target *scope) raw(name string) (
	value string,
	found bool,
) {
	for scoped := target; scoped != nil; scoped = scoped.base {
		if value, found = scoped.values[name]; found {
			return value, true
		}
	}
	return "", false
}

func (target *scope) color(name string) (
	resolved color,
	found bool,
) {
	if !strings.HasPrefix(name, tokenPrefix) {
		return parseColor(name)
	}
	for range maxAliasHops {
		value, exists := target.raw(name)
		if !exists {
			return color{}, false
		}
		alias, isAlias := aliasOf(value)
		if !isAlias {
			return parseColor(value)
		}
		name = alias
	}
	return color{}, false
}

func aliasOf(value string) (
	name string,
	isAlias bool,
) {
	inner, opened := strings.CutPrefix(value, varOpen)
	name, closed := strings.CutSuffix(inner, varClose)
	return name, opened && closed && strings.HasPrefix(name, tokenPrefix)
}
