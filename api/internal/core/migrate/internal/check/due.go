package check

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/backup"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/disk"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/halt"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/view"
)

type Due struct {
	Step  step.Step
	Copy  bool
	Bytes int64
	Free  uint64
	Kept  string
	Gone  string
	Extra []string
}

func DueBackup(
	h home.Home,
	v view.View,
	free disk.FreeBytesFunc,
	pending []step.Step,
	plans []change.Plan,
) (
	due Due,
	err error,
) {
	i := slices.IndexFunc(plans, func(p change.Plan) bool { return p.RewritesState })
	if i < 0 {
		return Due{}, nil
	}
	due = Due{Step: pending[i]}
	for _, p := range plans {
		due.Extra = append(due.Extra, p.BacksUp...)
	}
	earlier := v.BackupInForce()
	kept, err := backup.Exists(earlier.Path)
	if err != nil {
		return Due{}, &halt.Fault{Reason: halt.Preflight, Step: due.Step, Cause: err}
	}
	if kept {
		due.Kept = earlier.Run
		return due, nil
	}
	due.Gone = earlier.Path
	stats, err := backup.Measure(h, due.Extra)
	if err != nil {
		return Due{}, &halt.Fault{Reason: halt.Preflight, Step: due.Step, Cause: err}
	}
	if stats.Files == 0 {
		return due, nil
	}
	available, err := backup.Room(h.Root(), stats.Bytes, free)
	if err != nil {
		return Due{}, &halt.Fault{Reason: halt.Preflight, Step: due.Step, Cause: err}
	}
	due.Copy, due.Bytes, due.Free = true, stats.Bytes, available
	return due, nil
}
