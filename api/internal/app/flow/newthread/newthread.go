package newthread

type Newthread struct {
	threads    CreateThreads
	starter    CreateStarter
	intents    CreateIntents
	settler    CreateSettler
	folders    CreateFolders
	extensions CreateExtensions
}

func New(
	threads CreateThreads,
	starter CreateStarter,
	intents CreateIntents,
	settler CreateSettler,
	folders CreateFolders,
	extensions CreateExtensions,
) *Newthread {
	return &Newthread{
		threads:    threads,
		starter:    starter,
		intents:    intents,
		settler:    settler,
		folders:    folders,
		extensions: extensions,
	}
}
