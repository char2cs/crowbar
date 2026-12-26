package spawnarg

type RunnerOptions struct {
	Executable string
	Cwd        string
	Env        []string
	MaxStdout  int
	MaxStderr  int
	Acquire    Acquire
}
