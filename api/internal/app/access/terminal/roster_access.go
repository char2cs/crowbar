package terminal

type rosterAccess struct {
	engine SessionIndex
}

func NewRoster(
	engine SessionIndex,
) Roster {
	return rosterAccess{engine: engine}
}

func (r rosterAccess) ForThread(
	threadID string,
) []Session {
	return r.describe(r.engine.ListSessionsForThread(threadID))
}

func (r rosterAccess) ForSpace(
	spaceID string,
) []Session {
	return r.describe(r.engine.ListSessionsForSpace(spaceID))
}

func (r rosterAccess) describe(
	ids []string,
) (
	sessions []Session,
) {
	sessions = make([]Session, 0, len(ids))
	for _, id := range ids {
		state, ok := r.engine.StateOf(id)
		if !ok {
			continue
		}
		sessions = append(sessions, Session{ID: id, State: state})
	}
	return sessions
}
