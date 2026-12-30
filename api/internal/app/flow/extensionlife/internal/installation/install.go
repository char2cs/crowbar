package installation

import (
	"context"
	"errors"
	"fmt"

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
	chats    apply.CommandChats
}

func New(
	packages apply.CommandPackages,
	cancel apply.CommandCancel,
	spaces apply.CommandSpaces,
	folders apply.CommandFolders,
	settings record.CommandSettings,
	storage record.CommandStorage,
	secrets record.CommandSecrets,
	chats apply.CommandChats,
) Installer {
	return &install{
		packages: packages,
		cancel:   cancel,
		spaces:   spaces,
		folders:  folders,
		settings: settings,
		storage:  storage,
		secrets:  secrets,
		chats:    chats,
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
		wrapUninstall(id, l.chats.HaltOwned(ctx, id)),
		wrapUninstall(id, l.detachFolders(ctx, id)),
		wrapUninstall(id, l.deleteSettings(ctx, id)),
		wrapUninstall(id, l.storage.Purge(ctx, id)),
	)
	kept := l.purgeSecrets(ctx, id)
	var remain notice.SecretsRemain
	if !errors.As(kept, &remain) {
		cleaned = errors.Join(cleaned, wrapUninstall(id, kept))
	}
	if cleaned != nil {
		return cleaned
	}
	if err := l.packages.Remove(ctx, id); err != nil {
		return wrapUninstall(id, err)
	}
	return wrapUninstall(id, kept)
}

func (l *install) purgeSecrets(
	ctx context.Context,
	id extension.ID,
) error {
	never, err := l.packages.NeverHeldSecrets(ctx, id)
	if err != nil || never {
		return err
	}
	return l.secrets.Purge(ctx, id)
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
