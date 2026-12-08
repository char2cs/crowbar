package pool

type job struct {
	export  string
	args    []any
	done    chan struct{}
	results []any
	err     error
}
