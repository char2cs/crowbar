package model

import "slices"

const SpacePrefix = "space-"

type Space struct {
	ID      string   `json:"id"`
	Folders []Folder `json:"folders"`
	Threads []Thread `json:"threads"`
	Records []Record `json:"records"`
	Refused []string `json:"refused"`
}

func (s *Space) DropFolders(
	gone func(Folder) bool,
) {
	dropped := map[string]bool{}
	for _, candidate := range s.Folders {
		dropped[candidate.ID] = gone(candidate)
	}
	s.Folders = slices.DeleteFunc(s.Folders, func(candidate Folder) bool { return dropped[candidate.ID] })
	kept := s.Threads[:0]
	for _, placed := range s.Threads {
		if dropped[placed.Folder] {
			s.DropRecord(placed.Thread)
			continue
		}
		kept = append(kept, placed)
	}
	s.Threads = kept
}

func (s *Space) DropRecord(
	id string,
) {
	s.Records = slices.DeleteFunc(s.Records, func(candidate Record) bool { return candidate.ID == id })
}

func (s *Space) Detach(
	owner string,
) {
	for index := range s.Folders {
		if s.Folders[index].Owner == owner {
			s.Folders[index].Detached = true
		}
	}
}
