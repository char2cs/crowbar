package newthread

type Newthread struct {
	threads    CreateThreads
	operations CreateOperations
	folders    CreateFolders
	extensions CreateExtensions
}

func New(
	threads CreateThreads,
	operations CreateOperations,
	folders CreateFolders,
	extensions CreateExtensions,
) *Newthread {
	return &Newthread{threads: threads, operations: operations, folders: folders, extensions: extensions}
}
