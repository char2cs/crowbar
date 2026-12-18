package environment

import "io"

type Environment struct {
	Args       []string
	Lookup     func(string) (string, bool)
	Stdout     io.Writer
	Exit       func(code int)
	Executable string
	Parent     int
}
