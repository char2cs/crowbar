package extkit

import "context"

type killwriteTransition struct {
	name  string
	facts []string
	ready func(context.Context, *HarnessSession, RerunSubject) error
	fire  func(context.Context, *HarnessSession, RerunSubject) error
}

func transitions(
	subject RerunSubject,
) (
	steps []killwriteTransition,
	err error,
) {
	if subject.Update == "" {
		return nil, ErrNoUpdate
	}
	if subject.Migrate == "" {
		return nil, ErrNoMigrate
	}
	return []killwriteTransition{
		{name: "install", facts: []string{factExtensionChanged}, ready: removed, fire: installed},
		{name: "disable", facts: []string{factExtensionChanged, factDecorations}, ready: ensured, fire: disabled},
		{
			name:  "uninstall",
			facts: []string{factExtensionChanged, factFolderChanged, factFolderDeleted, factDecorations},
			ready: ensured,
			fire:  uninstalled,
		},
		{name: "update", facts: []string{factExtensionChanged}, ready: ensured, fire: updated},
		{name: "migrate", facts: []string{factExtensionChanged}, ready: ensured, fire: migrated},
	}, nil
}

func ensured(
	ctx context.Context,
	s *HarnessSession,
	subject RerunSubject,
) error {
	return s.ensureOn(ctx, subject)
}

func removed(
	ctx context.Context,
	s *HarnessSession,
	subject RerunSubject,
) error {
	if err := s.ensureOn(ctx, subject); err != nil {
		return err
	}
	_, err := s.Uninstall(ctx, subject.ID)
	return err
}

func installed(
	ctx context.Context,
	s *HarnessSession,
	subject RerunSubject,
) error {
	_, err := s.Install(ctx, subject.Package)
	return err
}

func disabled(
	ctx context.Context,
	s *HarnessSession,
	subject RerunSubject,
) error {
	return s.Disable(ctx, subject.ID)
}

func uninstalled(
	ctx context.Context,
	s *HarnessSession,
	subject RerunSubject,
) error {
	_, err := s.Uninstall(ctx, subject.ID)
	return err
}

func updated(
	ctx context.Context,
	s *HarnessSession,
	subject RerunSubject,
) error {
	_, err := s.Install(ctx, subject.Update)
	return err
}

func migrated(
	ctx context.Context,
	s *HarnessSession,
	subject RerunSubject,
) error {
	_, err := s.Install(ctx, subject.Migrate)
	return err
}
