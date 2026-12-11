package problem

type Problem struct {
	Code    Code   `json:"code"`
	Message string `json:"message"`
}

const internalMessage = "internal error"

func CodeOf(
	err error,
) Code {
	best := Internal
	walk(err, func(c Code) {
		if c.outranks(best) {
			best = c
		}
	})
	return best
}

func Of(
	err error,
) Problem {
	if err == nil {
		return Problem{Code: Internal, Message: internalMessage}
	}
	return Problem{Code: CodeOf(err), Message: messageOf(err)}
}

func DataOf(
	err error,
) (
	data any,
) {
	visit(err, func(node error) bool {
		coded, ok := asCoded(node)
		if !ok || coded.Data == nil {
			return false
		}
		data = coded.Data
		return true
	})
	return data
}
