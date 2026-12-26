package attachment

import "hash/maphash"

type Service struct {
	Resumable
	Direct
}

func New(
	attachmentsDir func(threadID string) string,
) Service {
	stored := &storage{dir: attachmentsDir, seed: maphash.MakeSeed()}
	return Service{Resumable: stored, Direct: stored}
}
