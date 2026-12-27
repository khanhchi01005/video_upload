package database

import (
	"context"
	"database/sql"
	"github.com/doug-martin/goqu/v9"
	"log"
)

var (
	TabNameAccountPasswords = goqu.T("account_passwords")
)

const (
	ColNameAccountPasswordsOfAccountID = "of_account_id"
	ColNameAccountPasswordsHash        = "hashed_password"
)

type AccountPassword struct {
	OfAccountID uint64 `db:"of_account_id"`
	Hash        string `db:"hashed_password"`
}

type AccountPasswordDataAccessor interface {
	CreateAccountPassword(ctx context.Context, accountPassword AccountPassword) error
	GetAccountPasswordByID(ctx context.Context, accountID uint64) (AccountPassword, error)
	UpdateAccountPassword(ctx context.Context, accountPassword AccountPassword) error
	WithDatabase(database Database) AccountPasswordDataAccessor
}

type accountPasswordDataAccessor struct {
	database Database
}

func NewAccountPasswordDataAccessor(database *goqu.Database) AccountPasswordDataAccessor {
	return &accountPasswordDataAccessor{
		database: database,
	}
}

func (a *accountPasswordDataAccessor) CreateAccountPassword(ctx context.Context, accountPassword AccountPassword) error {
	_, err := a.database.
		Insert(TabNameAccountPasswords).
		Rows(goqu.Record{
			ColNameAccountPasswordsOfAccountID: accountPassword.OfAccountID,
			ColNameAccountPasswordsHash:        accountPassword.Hash,
		}).
		Executor().
		ExecContext(ctx)

	if err != nil {
		log.Printf("failed to create password %v", err)
		return err
	}
	return nil
}

func (a *accountPasswordDataAccessor) GetAccountPasswordByID(ctx context.Context, accountID uint64) (AccountPassword, error) {
	accountPassword := AccountPassword{}
	found, err := a.database.
		From(TabNameAccountPasswords).
		Where(
			goqu.C(ColNameAccountPasswordsOfAccountID).Eq(accountID)).
		ScanStructContext(ctx, &accountPassword)

	if err != nil {
		log.Printf("failed to get account password %v", err)
		return AccountPassword{}, err
	}

	if !found {
		return AccountPassword{}, sql.ErrNoRows
	}
	return accountPassword, nil

}
func (a *accountPasswordDataAccessor) UpdateAccountPassword(ctx context.Context, accountPassword AccountPassword) error {
	_, err := a.database.
		Update(TabNameAccountPasswords).
		Set(goqu.Record{
			ColNameAccountPasswordsHash: accountPassword.Hash,
		}).
		Where(goqu.C(ColNameAccountPasswordsOfAccountID).Eq(accountPassword.OfAccountID)).
		Executor().
		ExecContext(ctx)

	if err != nil {
		log.Printf("failed to update passwords %v", err)
		return err
	}
	return nil
}
func (a *accountPasswordDataAccessor) WithDatabase(database Database) AccountPasswordDataAccessor {
	return &accountPasswordDataAccessor{
		database: database,
	}
}
