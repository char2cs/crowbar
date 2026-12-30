package broker

import (
	"log/slog"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/core/binpath"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/job"
	brokernet "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/net"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/orphan"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/secret"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
)

const (
	jobRecords = "job"
	jobOutputs = "job-output"
)

type jobs struct {
	worker    job.Worker
	shelf     job.Shelf
	leftovers orphan.Sweeper
}

func openJobs(
	env []string,
	timer clock.Source,
	runDirs string,
	secrets secret.Keychain,
	streamer brokernet.Streamer,
	log *slog.Logger,
) (
	opened jobs,
	err error,
) {
	records := filepath.Join(runDirs, jobRecords)
	store, err := orphan.NewStore(records)
	if err != nil {
		return jobs{}, err
	}
	opened.leftovers, err = orphan.NewFamilySweeper(records, quota.JobStopGrace, timer, log)
	if err != nil {
		return jobs{}, err
	}
	opened.shelf, err = job.NewShelf(filepath.Join(runDirs, jobOutputs))
	if err != nil {
		return jobs{}, err
	}
	opened.worker = job.New(env, binpath.NewResolver(), store, secrets, opened.shelf, streamer, timer)
	return opened, nil
}
