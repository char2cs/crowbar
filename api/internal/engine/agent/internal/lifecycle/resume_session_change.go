package lifecycle

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"

type resumeSessionChange int

const (
	sessionUnchanged resumeSessionChange = iota
	sessionChanged
	sessionConflicted
)

func changeOf(
	rows []transcript.AliasLedgerRow,
) resumeSessionChange {
	for _, row := range rows {
		if change := markerChange(row); change != sessionUnchanged {
			return change
		}
	}
	return sessionUnchanged
}

func markerChange(
	row transcript.AliasLedgerRow,
) resumeSessionChange {
	marker, err := transcript.LedgerDecodeBody[transcript.AliasLedgerMarker](row)
	if err != nil || row.Kind != transcript.LedgerKindMarker {
		return sessionUnchanged
	}
	switch marker.Kind {
	case transcript.LedgerMarkerSessionChanged:
		return sessionChanged
	case transcript.LedgerMarkerSessionConflict:
		return sessionConflicted
	}
	return sessionUnchanged
}
