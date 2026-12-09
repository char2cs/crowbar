package worktree

type HolderKind int

const (
	Free HolderKind = iota
	HeldByHome
	HeldByManaged
	HeldByExternal
)
