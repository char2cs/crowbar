package killwrite_test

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
			s.Records = slices.DeleteFunc(s.Records, func(candidate fakeRecord) bool { return candidate.ID == placed.Thread })
			continue
		}
		kept = append(kept, placed)
	}
	s.Threads = kept
}
