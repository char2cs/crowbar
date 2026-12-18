package renderfix

import (
	"context"
	"path/filepath"
)

type FakePaths struct{}

func (FakePaths) AttachmentsDir(
	home string,
	threadID string,
) string {
	return filepath.Join(home, "attachments", threadID)
}

func (FakePaths) RelayDir(
	home string,
	threadID string,
) string {
	return filepath.Join(home, "relay", threadID)
}

func (FakePaths) RunnerDir(
	home string,
	threadID string,
	runnerID string,
	provider string,
) string {
	return filepath.Join(home, "runners", threadID, runnerID, provider)
}

type FakeDirs struct {
	Created []string
	Reaped  []string
	Err     error
}

func (d *FakeDirs) Create(
	dir string,
) error {
	d.Created = append(d.Created, dir)
	return d.Err
}

func (d *FakeDirs) Reap(
	_ context.Context,
	_ string,
	dir string,
) {
	d.Reaped = append(d.Reaped, dir)
}
