package parse

import (
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/contract"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/lex"
)

func Parse(
	file string,
	src string,
) (
	pkg *contract.Package,
	err error,
) {
	tokens, err := lex.Tokenize(file, src)
	if err != nil {
		return nil, err
	}
	p := &witParser{file: file, tokens: tokens, pkg: &contract.Package{}}
	p.parseFile()
	if p.err != nil {
		return nil, p.err
	}
	return p.pkg, nil
}
