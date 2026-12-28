package crash

type crashLog struct {
	starts   streak
	jobs     map[string]*streak
	counters Counters
}

func (r *crashLog) Status() (status Status) {
	status = Status{State: StateHealthy, Counters: r.counters}
	if r.starts.broken() {
		status.State, status.Reason = StateCrashed, r.starts.reason
	}
	status.Stopped = r.stopped()
	return status
}

func (r *crashLog) stopped() (reasons map[string]string) {
	reasons = map[string]string{}
	for job, failures := range r.jobs {
		if failures.broken() {
			reasons[job] = failures.reason
		}
	}
	return reasons
}

func (r *crashLog) Called() {
	r.counters.Calls++
}

func (r *crashLog) Denied() {
	r.counters.DeniedGrants++
}

func (r *crashLog) TimedOut() {
	r.counters.Timeouts++
}

func (r *crashLog) Limited(
	limit Limit,
) {
	r.counters.LastLimit = limit
}

func (r *crashLog) Crashed() {
	r.counters.Crashes++
}

func (r *crashLog) Started() {
	r.starts = streak{}
}

func (r *crashLog) StartFailed(
	reason string,
) (
	crashed bool,
) {
	return r.starts.fail(reason)
}

func (r *crashLog) JobDone(
	job string,
) {
	delete(r.jobs, job)
}

func (r *crashLog) JobFailed(
	job string,
	reason string,
) (
	stopped bool,
) {
	failures, found := r.jobs[job]
	if !found {
		failures = &streak{}
		r.jobs[job] = failures
	}
	return failures.fail(reason)
}

func (r *crashLog) Stopped(
	job string,
) bool {
	failures, found := r.jobs[job]
	return found && failures.broken()
}

func (r *crashLog) Restart() {
	r.starts = streak{}
	r.jobs = map[string]*streak{}
}

func NewRecord() Record {
	return &crashLog{jobs: map[string]*streak{}}
}
