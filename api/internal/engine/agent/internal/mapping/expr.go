package mapping

type Expr []ExprAlternative

func Paths(paths ...string) (out Expr) {
	out = make(Expr, len(paths))
	for index, path := range paths {
		out[index] = Path(path)
	}
	return out
}

func (e Expr) Literal() string {
	if len(e) == 0 {
		return ""
	}
	return e[0].path
}
