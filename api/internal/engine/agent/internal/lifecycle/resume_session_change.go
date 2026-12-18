package lifecycle

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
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
	marker, err := ledger.DecodeBody[ledger.Marker](row)
	if err != nil || row.Kind != ledger.KindMarker {
		return sessionUnchanged
	}
	switch marker.Kind {
	case ledger.MarkerSessionChanged:
		return sessionChanged
	case ledger.MarkerSessionConflict:
		return sessionConflicted
	}
	return sessionUnchanged
}
