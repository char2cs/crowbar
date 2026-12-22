package coverage

import (
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"strings"
)

const (
	witExt         = ".wit"
	worldFile      = "world.wit"
	witSeparator   = "-"
	guestSeparator = "_"
	importPattern  = `import ([a-z][a-z0-9-]*);`
	funcPattern    = `^\s*%?([a-z][a-z0-9-]*):\s*(?:static\s+)?func\b`
	resourcePrefix = `^\s*resource\s+[a-z][a-z0-9-]*\s*\{`
	closingBrace   = `^\s*\}`
)

type coverageWit struct {
	iface  string
	name   string
	method bool
}

func (f coverageWit) String() string {
	return f.iface + "::" + f.name
}

func (f coverageWit) exercisedBy(
	sample coverageSample,
) bool {
	pattern := `\b` + regexp.QuoteMeta(f.String()) + `_?\b`
	if f.method {
		pattern = `\.` + regexp.QuoteMeta(f.name) + `\(`
	}
	return regexp.MustCompile(pattern).MatchString(sample.guest) || f.calledFromGo(sample.goGuest)
}

func importedFunctions(
	dir string,
) (
	functions []coverageWit,
	err error,
) {
	source := os.DirFS(dir)
	state, err := fs.ReadFile(source, worldFile)
	if err != nil {
		return nil, fmt.Errorf("read world: %w", err)
	}
	for _, found := range regexp.MustCompile(importPattern).FindAllStringSubmatch(string(state), -1) {
		listed, readErr := interfaceFunctions(source, found[1])
		if readErr != nil {
			return nil, readErr
		}
		functions = append(functions, listed...)
	}
	return functions, nil
}

func interfaceFunctions(
	source fs.FS,
	iface string,
) (
	functions []coverageWit,
	err error,
) {
	body, err := fs.ReadFile(source, iface+witExt)
	if err != nil {
		return nil, fmt.Errorf("read interface %s: %w", iface, err)
	}
	function := regexp.MustCompile(funcPattern)
	resource := regexp.MustCompile(resourcePrefix)
	closing := regexp.MustCompile(closingBrace)
	inResource := false
	for _, line := range strings.Split(string(body), "\n") {
		inResource = inResource || resource.MatchString(line)
		if found := function.FindStringSubmatch(line); found != nil {
			name := strings.ReplaceAll(found[1], witSeparator, guestSeparator)
			functions = append(functions, coverageWit{iface: iface, name: name, method: inResource})
		}
		inResource = inResource && !closing.MatchString(line)
	}
	return functions, nil
}
