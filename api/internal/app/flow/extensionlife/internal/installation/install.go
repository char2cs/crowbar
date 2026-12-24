package installation

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/apply"
	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/record"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/extension/notice"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const uninstallFailure = "extensionlife: uninstall %s: %w"

type install struct {
	packages apply.CommandPackages
	cancel   apply.CommandCancel
	spaces   apply.CommandSpaces
	folders  apply.CommandFolders
	settings record.CommandSettings
	storage  record.CommandStorage
	secrets  record.CommandSecrets
}

func New(
	packages apply.CommandPackages,
	cancel apply.CommandCancel,
	spaces apply.CommandSpaces,
	folders apply.CommandFolders,
	settings record.CommandSettings,
	storage record.CommandStorage,
	secrets record.CommandSecrets,
) Installer {
	return &install{
		packages: packages,
		cancel:   cancel,
		spaces:   spaces,
		folders:  folders,
		settings: settings,
		storage:  storage,
		secrets:  secrets,
	}
}

func (l *install) Install(
	ctx context.Context,
	path string,
) (
	installed *registry.Record,
	result extension.InstallResult,
	err error,
) {
	installed, result, err = l.packages.Install(ctx, path)
	if err != nil {
		return nil, "", fmt.Errorf("extensionlife: install %s: %w", path, err)
	}
	if err = l.cancel.Cancel(ctx, installed.ID); err != nil {
		return installed, "", fmt.Errorf("extensionlife: install %s: %w", path, err)
	}
	return installed, result, nil
}

func (l *install) Uninstall(
	ctx context.Context,
	id extension.ID,
) error {
	if err := l.packages.BeginRemoval(ctx, id); err != nil {
		return fmt.Errorf(uninstallFailure, id, err)
	}
	cleaned := errors.Join(
		wrapUninstall(id, l.detachFolders(ctx, id)),
		wrapUninstall(id, l.deleteSettings(ctx, id)),
		wrapUninstall(id, l.storage.Purge(ctx, id)),
	)
	cleaned = errors.Join(cleaned, wrapUninstall(id, l.purgeSecrets(ctx, id)))
	if cleaned != nil {
		return cleaned
	}
	return wrapUninstall(id, l.packages.Remove(ctx, id))
}

func (l *install) purgeSecrets(
	ctx context.Context,
	id extension.ID,
) error {
	never, err := l.packages.NeverHeldSecrets(ctx, id)
	if err != nil || never {
		return err
	}
	err = l.secrets.Purge(ctx, id)
	var remain notice.SecretsRemain
	if !errors.As(err, &remain) {
		return err
	}
	slog.WarnContext(ctx, "extensionlife: removed with secrets possibly left behind", "notice", remain.Error())
	return nil
}

func wrapUninstall(
	id extension.ID,
	err error,
) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf(uninstallFailure, id, err)
}
