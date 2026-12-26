package arg

const (
	DiffOp          = "diff"
	RevParseOp      = "rev-parse"
	StatusOp        = "status"
	LogOp           = "log"
	ListFilesOp     = "ls-files"
	OthersFlag      = "--others"
	NotIgnoredFlag  = "--exclude-standard"
	NoIndexFlag     = "--no-index"
	EmptySide       = "/dev/null"
	RenameFlag      = "-M"
	NulFlag         = "-z"
	ContextFlag     = "-U3"
	WiderFlag       = "-U4"
	NameStatusFlag  = "--name-status"
	NumstatFlag     = "--numstat"
	PathsFollow     = "--"
	RangeMarker     = ".."
	HeadRevision    = "HEAD"
	LiteralPathspec = ":(top,literal)"
	optionPrefix    = "-"
)
