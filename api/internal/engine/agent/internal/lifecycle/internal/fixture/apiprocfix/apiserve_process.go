package apiprocfix

import (
	"os/exec"
)

type FakeBinPath struct{}

func (FakeBinPath) Resolve(
	name string,
) string {
	path, err := exec.LookPath(name)
	if err != nil {
		return name
	}
	return path
}
