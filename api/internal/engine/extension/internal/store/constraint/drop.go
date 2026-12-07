package constraint

import "context"

func (s *Store) DropExtension(
	ctx context.Context,
	extension string,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.delete(ctx, extension)
}

func (s *Store) DropFileWrite(
	ctx context.Context,
	extension string,
	covered func(folder string) bool,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept, err := s.load(ctx, extension)
	if err != nil {
		return err
	}
	for folder, rules := range kept {
		if covered(folder) {
			withoutFileWrite(kept, folder, rules)
		}
	}
	return s.store(ctx, extension, kept)
}

func withoutFileWrite(
	kept folders,
	folder string,
	rules []Rule,
) {
	remaining := make([]Rule, 0, len(rules))
	for _, rule := range rules {
		if rule.On != FileWrite {
			remaining = append(remaining, rule)
		}
	}
	if len(remaining) == 0 {
		delete(kept, folder)
		return
	}
	kept[folder] = remaining
}
