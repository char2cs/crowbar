package change

type Deps struct {
	Folders    Folders
	Status     StatusReader
	Diff       DiffReader
	Threads    Threads
	Strategies Strategies
	Pulls      Pulls
	Logger     Logger
}
