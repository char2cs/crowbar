package lifecycle

type RunnerExit struct {
	Code   int
	Screen string
	Resume ResumeWatch
}
