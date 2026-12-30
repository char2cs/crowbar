package program

import "io"

type Streams struct {
	Input   []byte
	Output  io.Writer
	Log     io.Writer
	Started func()
}
