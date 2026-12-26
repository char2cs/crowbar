package tool

type PatchHunk struct {
	OldStart int
	NewStart int
	Lines    []string
}
