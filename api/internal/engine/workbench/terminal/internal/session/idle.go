package session

func (s *Session) isIdleLocked() bool {
	if !s.hasProcess() {
		return false
	}
	fg, shellPgid, ok := s.foregroundGroups()
	return ok && fg == shellPgid
}
