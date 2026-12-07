package session

func (s *Session) checkForegroundResetLocked() {
	if !s.hasProcess() || !s.model.live() {
		return
	}
	fg, shellPgid, ok := s.foregroundGroups()
	if !ok {
		return
	}
	if fg == shellPgid && s.lastForegroundPgid != shellPgid {
		s.mutateModelLocked(s.model.OnForegroundReset)
		s.dirty = true
		s.lastBlob = nil
	}
	s.lastForegroundPgid = fg
}

func (s *Session) foregroundGroups() (
	foreground int,
	shell int,
	ok bool,
) {
	foreground, err := s.foregroundPgid(s.ptmx.Fd())
	if err != nil {
		return 0, 0, false
	}
	shell, err = s.pgidOf(s.cmd.Process.Pid)
	if err != nil {
		return 0, 0, false
	}
	return foreground, shell, true
}

func (s *Session) latchForeground() {
	if pgid, err := s.pgidOf(s.cmd.Process.Pid); err == nil {
		s.lastForegroundPgid = pgid
	}
}

func (s *Session) hasProcess() bool {
	hasCommand := s.cmd != nil && s.cmd.Process != nil
	return s.ptmx != nil && hasCommand
}
