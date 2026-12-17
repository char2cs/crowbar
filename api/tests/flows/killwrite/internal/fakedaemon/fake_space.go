package fakedaemon

import "slices"

type fakeSpace struct {
	ID      string       `json:"id"`
	Folders []fakeFolder `json:"folders"`
	Threads []fakeThread `json:"threads"`
	Records []fakeRecord `json:"records"`
}

func (s *fakeSpace) dropFolders(
	gone func(fakeFolder) bool,
) {
	dropped := map[string]bool{}
	for _, candidate := range s.Folders {
		dropped[candidate.ID] = gone(candidate)
	}
	s.Folders = slices.DeleteFunc(s.Folders, func(candidate fakeFolder) bool { return dropped[candidate.ID] })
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

func (s *fakeSpace) dropRecord(
	id string,
) {
	s.Records = slices.DeleteFunc(s.Records, func(candidate fakeRecord) bool { return candidate.ID == id })
}

func (s *fakeSpace) detach(
	owner string,
) {
	for index := range s.Folders {
		if s.Folders[index].Owner == owner {
			s.Folders[index].Detached = true
		}
	}
}
