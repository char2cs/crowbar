package roster

type accessor struct {
	engine SessionIndex
}

func New(
	engine SessionIndex,
) Roster {
	return accessor{engine: engine}
}

func (r accessor) ForThread(
	threadID string,
) []Session {
	return r.describe(r.engine.ListSessionsOf(threadID))
}

func (r accessor) ForSpace(
	spaceID string,
) []Session {
	return r.describe(r.engine.ListSessionsOf(spaceID))
}

func (r accessor) ForRow(
	folderID string,
) []Session {
	return r.describe(r.engine.ListSessionsOf(folderID))
}

func (r accessor) describe(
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
