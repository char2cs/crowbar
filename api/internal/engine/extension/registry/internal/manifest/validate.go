package manifest

func validate(parsed Manifest) error {
	checks := []func(Manifest) error{
		validateIdentity,
		validateWorld,
		validateFiles,
		validateLimits,
		validateGrants,
		validateFolders,
		validateDeclared,
		validateActions,
		validateCommands,
		validatePages,
		validateModals,
		validateAttachments,
		validateReferences,
		validateSettings,
		validateTools,
		validateEvents,
		validateSchedule,
		validateInterop,
	}
	for _, check := range checks {
		if err := check(parsed); err != nil {
			return err
		}
	}
	return nil
}
