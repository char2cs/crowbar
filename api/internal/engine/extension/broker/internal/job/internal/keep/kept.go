package keep

import "io"

type Kept interface {
	Output() (output io.Writer)
	Log() (log io.Writer)
	Close() (outputBytes, logBytes int64, err error)
}
