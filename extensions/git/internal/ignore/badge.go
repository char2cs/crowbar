package ignore

const (
	IconWarning  = "warning"
	ToneNegative = "negative"
)

type Badge struct {
	Icon    string
	Tone    string
	Tooltip string
}
