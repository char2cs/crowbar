package world

import "slices"

type FakeSpace struct {
	ID      string       `json:"id"`
	Folders []FakeFolder `json:"folders"`
	Threads []FakeThread `json:"threads"`
	Records []FakeRecord `json:"records"`
}

func (s *FakeSpace) DropFolders(
	gone func(FakeFolder) bool,
) {
	dropped := map[string]bool{}
	for _, candidate := range s.Folders {
		dropped[candidate.ID] = gone(candidate)
	}
	s.Folders = slices.DeleteFunc(s.Folders, func(candidate FakeFolder) bool { return dropped[candidate.ID] })
	kept := s.Threads[:0]
	for _, placed := range s.Threads {
		if dropped[placed.Folder] {
			s.dropRecord(placed.Thread)
			continue
		}
		kept = append(kept, placed)
	}
	s.Threads = kept
}

func (s *FakeSpace) dropRecord(
	id string,
) {
	s.Records = slices.DeleteFunc(s.Records, func(candidate FakeRecord) bool { return candidate.ID == id })
}

func (s *FakeSpace) Detach(
	owner string,
) {
	for index := range s.Folders {
		if s.Folders[index].Owner == owner {
			s.Folders[index].Detached = true
		}
	}
}
