package problem

type Problem struct {
	Code      Code   `json:"code"`
	Message   string `json:"message"`
	Extension string `json:"extension,omitempty"`
}

const internalMessage = "internal error"

const ExtensionDataKey = "extension"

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
	return Problem{Code: CodeOf(err), Message: messageOf(err), Extension: extensionOf(err)}
}

func extensionOf(
	err error,
) string {
	data, _ := DataOf(err).(map[string]any)
	id, _ := data[ExtensionDataKey].(string)
	return id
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
