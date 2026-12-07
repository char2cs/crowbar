package watch

type Matcher interface {
	MatchFile(absPath string) bool
	MatchDir(absPath string) bool
}
