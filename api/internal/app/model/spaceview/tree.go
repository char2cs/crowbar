package spaceview

import "github.com/char2cs/crowbar/api/internal/app/model/folderview"

type Tree struct {
	Space   string                  `json:"spaceId"`
	Folders []folderview.View       `json:"folders"`
	Threads []folderview.ThreadView `json:"threads"`
}
