package reference

import (
	"fmt"
)

type dispatching struct {
	home           func() (string, error)
	attachmentsDir func(crowbarHome, threadID string) string
}

func NewDispatcher(
	home func() (string, error),
	attachmentsDir func(crowbarHome, threadID string) string,
) Dispatcher {
	return &dispatching{home: home, attachmentsDir: attachmentsDir}
}

func (d *dispatching) Dispatch(
	threadID string,
	text string,
) (
	string,
	error,
) {
	home, err := d.home()
	if err != nil {
		return "", fmt.Errorf("prompt: send: home: %w", err)
	}
	return Materialize(d.attachmentsDir(home, threadID), threadID, text), nil
}
