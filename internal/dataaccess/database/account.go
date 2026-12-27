package database

import (
	"context"
	"database/sql"
	"github.com/doug-martin/goqu/v9"
	"log"
)

var TabNameAccount = goqu.T("accounts")

const (
	ColNameAccountID   = "id"
	ColNameAccountName = "account_name"
)

type Account struct {
	ID          uint64 `db:"id"`
	AccountName string `db:"account_name"`
}

type AccountDataAccessor interface {
	CreateAccount(ctx context.Context, accountName string) (uint64, error)
	GetAccountByID(ctx context.Context, accountID uint64) (Account, error)
	GetAccountByName(ctx context.Context, accountName string) (Account, error)
	UpdateAccount(ctx context.Context, account Account) error
	WithDatabase(database Database) AccountDataAccessor
}

type accountDataAccessor struct {
	database Database
}

func NewAccountDataAccessor(database *goqu.Database) AccountDataAccessor {
	return &accountDataAccessor{
		database: database,
	}
}

func (a *accountDataAccessor) CreateAccount(ctx context.Context, accountName string) (uint64, error) {
	result, err := a.database.
		Insert(TabNameAccount).
		Rows(goqu.Record{
			ColNameAccountName: accountName,
		}).
		Executor().
		ExecContext(ctx)
	if err != nil {
		log.Printf("failed to create account %v", err)
		return 0, err
	}

	accountID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return uint64(accountID), nil
}

func (a *accountDataAccessor) GetAccountByID(ctx context.Context, accountID uint64) (Account, error) {
	account := Account{}
	found, err := a.database.
		From(TabNameAccount).
		Where(
			goqu.C(ColNameAccountID).Eq(accountID)).
		ScanStructContext(ctx, &account)

	if err != nil {
		return Account{}, err
	}

	if !found {
		return Account{}, sql.ErrNoRows
	}
	return account, nil
}

func (a *accountDataAccessor) GetAccountByName(ctx context.Context, accountName string) (Account, error) {
	account := Account{}
	found, err := a.database.
		From(TabNameAccount).
		Where(
			goqu.C(ColNameAccountName).Eq(accountName)).
		ScanStructContext(ctx, &account)

	if err != nil {
		return Account{}, err
	}

	if !found {
		return Account{}, sql.ErrNoRows
	}
	return account, nil
}

func (a *accountDataAccessor) UpdateAccount(ctx context.Context, account Account) error {
	_, err := a.database.
		Update(TabNameAccount).
		Set(goqu.Record{
			ColNameAccountName: account.AccountName,
		}).
		Where(goqu.C(ColNameAccountID).Eq(account.ID)).
		Executor().
		ExecContext(ctx)

	if err != nil {
		log.Printf("failed to update account name %v", err)
		return err
	}
	return nil
}

func (a *accountDataAccessor) WithDatabase(database Database) AccountDataAccessor {
	return &accountDataAccessor{
		database: database,
	}
}
