package decoration

type Session struct {
	Entries   Entries
	Counter   Counter
	Scanner   Scanner
	Revisions Revisions
	Native    any
}
