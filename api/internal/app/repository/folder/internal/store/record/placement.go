package record

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

const PlacementsTable = "placements"

type PlacementRecord struct {
	Thread       string `json:"thread"       gorm:"column:thread;primaryKey"`
	Space        string `json:"space"        gorm:"column:space;index"`
	Folder       string `json:"folder"       gorm:"column:folder"`
	ParentThread string `json:"parentThread" gorm:"column:parent_thread"`
	Order        int    `json:"order"        gorm:"column:ord"`
}

func (PlacementRecord) TableName() string {
	return PlacementsTable
}

func PlacementRecordOf(
	space string,
	thread domain.ThreadID,
	placed folder.Placement,
) PlacementRecord {
	return PlacementRecord{
		Thread:       thread.String(),
		Space:        space,
		Folder:       placed.Folder,
		ParentThread: placed.ParentThread.String(),
		Order:        placed.Order,
	}
}

func (r PlacementRecord) Placement() folder.Placement {
	return folder.Placement{
		Folder:       r.Folder,
		ParentThread: domain.ThreadID(r.ParentThread),
		Order:        r.Order,
	}
}
