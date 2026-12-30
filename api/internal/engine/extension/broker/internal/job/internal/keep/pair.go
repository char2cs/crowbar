package keep

import (
	"errors"
	"io"
)

type pair struct {
	output *capped
	log    *capped
}

func (p *pair) Output() (output io.Writer) {
	return p.output
}

func (p *pair) Log() (log io.Writer) {
	return p.log
}

func (p *pair) Close() (
	outputBytes int64,
	logBytes int64,
	err error,
) {
	err = errors.Join(p.output.close(), p.log.close())
	return p.output.size, p.log.size, err
}
