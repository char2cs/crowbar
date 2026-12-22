package newthread

type Newthread struct {
	threads    CreateThreads
	starter    CreateStarter
	settler    CreateSettler
	folders    CreateFolders
	extensions CreateExtensions
	failer     CreateFailer
}

func New(
	threads CreateThreads,
	starter CreateStarter,
	settler CreateSettler,
	folders CreateFolders,
	extensions CreateExtensions,
	failer CreateFailer,
) *Newthread {
	return &Newthread{
		threads:    threads,
		starter:    starter,
		settler:    settler,
		folders:    folders,
		extensions: extensions,
		failer:     failer,
	}
}
