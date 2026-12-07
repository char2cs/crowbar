package model

type PatchHunk struct {
	OldStart int
	NewStart int
	Lines    []string
}
