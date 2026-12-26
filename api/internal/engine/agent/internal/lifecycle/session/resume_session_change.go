package session

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

type resumeSessionChange int

const (
	sessionUnchanged resumeSessionChange = iota
	sessionChanged
	sessionConflicted
)

func changeOf(
	rows []ledger.Row,
) resumeSessionChange {
	for _, row := range rows {
		if change := markerChange(row); change != sessionUnchanged {
			return change
		}
	}
	return sessionUnchanged
}

func markerChange(
	row ledger.Row,
) resumeSessionChange {
	marker, err := ledger.DecodeBody[session.Marker](row)
	if err != nil || row.Kind != ledger.KindMarker {
		return sessionUnchanged
	}
	switch marker.Kind {
	case session.MarkerSessionChanged:
		return sessionChanged
	case session.MarkerSessionConflict:
		return sessionConflicted
	}
	return sessionUnchanged
}
