package conform

type Resumer interface {
	ResumeArg() (string, bool)

	RefusedResume(
		exitCode int,
		screen string,
	) (string, bool)
}
