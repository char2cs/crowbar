package ledger

func (s State) LiveRunner() (
	RunnerStarted,
	bool,
) {
	return s.live, s.hasLive
}

func (s State) LastExit() (
	RunnerExit,
	bool,
) {
	return s.lastExit, s.hasExit
}

func (s State) LastLaunch(provider string) RunnerStarted { return s.launches[provider] }

func (s *State) applyRunnerStarted(r Row) {
	if body, err := DecodeBody[RunnerStarted](r); err == nil {
		s.live, s.hasLive = body, true
		if s.launches == nil {
			s.launches = map[string]RunnerStarted{}
		}
		s.launches[body.Provider] = body
	}
}

func (s *State) applyRunnerExited(r Row) {
	body, err := DecodeBody[RunnerExited](r)
	if err != nil {
		return
	}
	if s.hasLive && s.live.RunnerID == body.RunnerID {
		s.live, s.hasLive = RunnerStarted{}, false
	}
	s.lastExit = RunnerExit{RunnerID: body.RunnerID, Reason: body.Reason, ExitCode: body.ExitCode, At: r.At}
	s.hasExit = true
	s.abandonAsks(func(a PendingAsk) bool { return s.keys.ranOn(a.TurnID, body.RunnerID) })
	for id, sh := range s.shells {
		if sh.Live() && s.keys.ranOn(sh.TurnID, body.RunnerID) {
			sh.Status = ShellStopped
			s.shells[id] = sh
		}
	}
}

func Exit(
	st State,
	e RunnerExited,
	reason string,
) (
	[]Row,
	error,
) {
	rows, err := proceedAsksOf(st, e.RunnerID)
	if err != nil {
		return nil, err
	}
	if t, ok := st.RunningTurn(); ok && t.RunnerID == e.RunnerID {
		ended, err := EndTurn(st, TurnStatusInterrupted, reason)
		if err != nil {
			return nil, err
		}
		rows = append(rows, ended...)
	}
	row, err := NewRow(KindRunnerExited, "", "", e)
	if err != nil {
		return nil, err
	}
	settled, err := SettleCarried(st, e.RunnerID, reason)
	if err != nil {
		return nil, err
	}
	return append(append(rows, row), settled...), nil
}

func proceedAsksOf(
	st State,
	runnerID string,
) (
	rows []Row,
	err error,
) {
	for _, a := range st.PendingAsks() {
		if !st.keys.ranOn(a.TurnID, runnerID) {
			continue
		}
		resolved, err := ResolveAsk(st, a.AskID, ResolutionProceeded, nil)
		if err != nil {
			return nil, err
		}
		rows = append(rows, resolved...)
	}
	return rows, nil
}
