package logic

import (
	"context"
	"database/sql"
	"errors"

	"github.com/doug-martin/goqu/v9"

	"video_upload/internal/dataaccess/database"
)

var (
	ErrInvalidCredentials = errors.New("invalid account name or password")
)

type CreateAccountParams struct {
	AccountName string
	Password    string
}

type CreateAccountOutput struct {
	AccountID   uint64
	AccountName string
}

type CreateSessionParams struct {
	AccountName string
	Password    string
}

type GetAccountParams struct {
	SessionID string 
}

type GetAccountOutput struct {
	AccountID   uint64
	AccountName string
}

type UpdateAccountParams struct {
	SessionID   string 
	AccountName string
	Password    string
}

type CreateSessionOutput struct {
	AccountID uint64
	SessionID string 
}

type DeleteSessionParams struct {
	SessionID string 
}

type Account interface {
	CreateAccount(ctx context.Context, params CreateAccountParams) (CreateAccountOutput, error)
	GetAccount(ctx context.Context, params GetAccountParams) (GetAccountOutput, error)
	UpdateAccount(ctx context.Context, params UpdateAccountParams) error
	CreateSession(ctx context.Context, params CreateSessionParams) (CreateSessionOutput, error)
	DeleteSession(ctx context.Context, params DeleteSessionParams) error
}

type account struct {
	accountDataAccessor         database.AccountDataAccessor
	accountPasswordDataAccessor database.AccountPasswordDataAccessor
	hashLogic                   Hash
	sessionLogic                Session 
	goquDatabase                *goqu.Database
}

func NewAccount(
	accountDataAccessor database.AccountDataAccessor,
	accountPasswordDataAccessor database.AccountPasswordDataAccessor,
	hashLogic Hash,
	sessionLogic Session, 
	goquDatabase *goqu.Database,
) Account {
	return &account{
		accountDataAccessor:         accountDataAccessor,
		accountPasswordDataAccessor: accountPasswordDataAccessor,
		hashLogic:                   hashLogic,
		sessionLogic:                sessionLogic, // ĐỔI
		goquDatabase:                goquDatabase,
	}
}

func (a *account) CreateAccount(ctx context.Context, params CreateAccountParams) (CreateAccountOutput, error) {
	var (
		accountID uint64
		err       error
	)
	txErr := a.goquDatabase.WithTx(func(td *goqu.TxDatabase) error {
		accountID, err = a.accountDataAccessor.WithDatabase(td).CreateAccount(ctx, params.AccountName)
		if err != nil {
			return err
		}

		hashedPassword, hashedErr := a.hashLogic.Hash(ctx, params.Password)
		if hashedErr != nil {
			return hashedErr
		}

		err = a.accountPasswordDataAccessor.WithDatabase(td).CreateAccountPassword(ctx, database.AccountPassword{
			OfAccountID: accountID,
			Hash:        hashedPassword,
		})
		if err != nil {
			return err
		}
		return nil
	})
	if txErr != nil {
		return CreateAccountOutput{}, txErr
	}
	return CreateAccountOutput{
		AccountID:   accountID,
		AccountName: params.AccountName,
	}, nil
}


func (a *account) UpdateAccount(ctx context.Context, params UpdateAccountParams) error {
	accountID, err := a.sessionLogic.GetAccountID(ctx, params.SessionID)
	if err != nil {
		return err
	}

	return a.goquDatabase.WithTx(func(td *goqu.TxDatabase) error {
		if params.AccountName != "" {
			err := a.accountDataAccessor.WithDatabase(td).UpdateAccount(ctx, database.Account{
				ID:          accountID,
				AccountName: params.AccountName,
			})
			if err != nil {
				return err
			}
		}

		if params.Password != "" {
			hashedPassword, err := a.hashLogic.Hash(ctx, params.Password)
			if err != nil {
				return err
			}

			err = a.accountPasswordDataAccessor.WithDatabase(td).UpdateAccountPassword(ctx, database.AccountPassword{
				OfAccountID: accountID,
				Hash:        hashedPassword,
			})
			if err != nil {
				return err
			}

			
			return a.sessionLogic.WithDatabase(td).DeleteAllOfAccount(ctx, accountID)
		}

		return nil
	})
}

func (a *account) GetAccount(ctx context.Context, params GetAccountParams) (GetAccountOutput, error) {
	accountID, err := a.sessionLogic.GetAccountID(ctx, params.SessionID)
	if err != nil {
		return GetAccountOutput{}, err
	}

	existingAccount, err := a.accountDataAccessor.GetAccountByID(ctx, accountID)
	if err != nil {
		return GetAccountOutput{}, err
	}

	return GetAccountOutput{
		AccountID:   existingAccount.ID,
		AccountName: existingAccount.AccountName,
	}, nil
}

func (a *account) CreateSession(ctx context.Context, params CreateSessionParams) (CreateSessionOutput, error) {
	existingAccount, err := a.accountDataAccessor.GetAccountByName(ctx, params.AccountName)
	if errors.Is(err, sql.ErrNoRows) {
		return CreateSessionOutput{}, ErrInvalidCredentials
	}
	if err != nil {
		return CreateSessionOutput{}, err
	}

	existingAccountPassword, err := a.accountPasswordDataAccessor.GetAccountPasswordByID(ctx, existingAccount.ID)
	if err != nil {
		return CreateSessionOutput{}, err
	}

	isEqual, err := a.hashLogic.IsHashEqual(ctx, params.Password, existingAccountPassword.Hash)
	if err != nil {
		return CreateSessionOutput{}, err
	}
	if !isEqual {
		return CreateSessionOutput{}, ErrInvalidCredentials
	}

	
	sessionID, err := a.sessionLogic.Create(ctx, existingAccount.ID)
	if err != nil {
		return CreateSessionOutput{}, err
	}

	return CreateSessionOutput{
		AccountID: existingAccount.ID,
		SessionID: sessionID, 
	}, nil
}


func (a *account) DeleteSession(ctx context.Context, params DeleteSessionParams) error {
	return a.sessionLogic.Delete(ctx, params.SessionID) // ĐỔI
}