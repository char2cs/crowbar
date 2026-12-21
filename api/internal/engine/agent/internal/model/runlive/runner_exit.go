package runlive

type RunnerExit struct {
	Code   int
	Screen string
	Resume ResumeWatch
}
