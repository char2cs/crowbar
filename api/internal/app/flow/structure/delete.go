package structure

type Delete struct {
	folders DeleteFolders
	threads DeleteThreads
}

func NewDelete(
	folders DeleteFolders,
	threads DeleteThreads,
) *Delete {
	return &Delete{folders: folders, threads: threads}
}
