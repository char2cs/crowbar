package start

import (
	"context"
	"fmt"

	txpkg "github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/tx"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func Import(
	ctx context.Context,
	ops store.Operations,
	imported domainoperation.Operation,
) error {
	if imported.ID == "" {
		return fmt.Errorf("repository/operation: import: id is empty: %w", problem.ErrInvalidArgument)
	}
	if _, err := operationID(imported.ID); err != nil {
		return fmt.Errorf("repository/operation: import: %w", err)
	}
	if !carried(imported) {
		return fmt.Errorf("repository/operation: import %s: only a failed or an unfinished delete is carried: %w", imported.ID, problem.ErrInvalidArgument)
	}
	_, err := txpkg.InTx(ctx, ops, func(
		ctx context.Context,
		tx store.Tx,
	) (
		domainoperation.Operation,
		error,
	) {
		found, err := tx.Find(ctx, imported.ID)
		if err != nil {
			return domainoperation.Operation{}, err
		}
		if found != nil {
			return *found, nil
		}
		return txpkg.Persist(ctx, tx, imported)
	})
	return err
}

func carried(
	imported domainoperation.Operation,
) bool {
	return imported.State == domainoperation.Failed || unfinishedDelete(imported)
}

func unfinishedDelete(
	imported domainoperation.Operation,
) bool {
	return imported.State == domainoperation.Lapsed &&
		imported.Action != nil &&
		imported.Origin == origin.UserOrigin() &&
		imported.Consent == imported.ResumeConsent
}
