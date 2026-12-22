package server

func (s *Session) OpenDocs() []string { return s.docs.List() }
