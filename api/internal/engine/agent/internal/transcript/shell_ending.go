package transcript

type ShellEnding struct {
	Status, Tail, Summary string
	ExitCode              *int
}
