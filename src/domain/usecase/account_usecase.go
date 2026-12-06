package usecase

import (
	"context"
	"errors"

	"github.com/dkasemodel/account/src/domain/model"
	"github.com/dkasemodel/account/src/domain/repository"
	"github.com/dkasemodel/account/src/infra/shared/logging"
)

var (
	ErrInvalidDocNumber       = errors.New("invalid document number")
	ErrDocNumberAlreadyExists = errors.New("account already exists with the document number")
	ErrAccountNotFound        = errors.New("account not found")
)

type IAccountUsecase interface {
	Create(context context.Context, data *model.CreateAccountRequest) (*model.Account, error)
	GetById(context context.Context, id uint) (*model.Account, error)
}

type AccountUsecase struct {
	repo repository.AccountRepository
}

func NewAccountUsecase(repo repository.AccountRepository) *AccountUsecase {
	logging.Debug("creating account_usecase...")
	return &AccountUsecase{repo: repo}
}

func (uc *AccountUsecase) Create(context context.Context, data *model.CreateAccountRequest) (*model.Account, error) {
	docNumber, err := normalizeDocNumber(data.DocNumber)
	if err != nil {
		return nil, err
	}

	logging.Debug("creating new account for: %s", docNumber)

	exists, err := uc.repo.ExistsByDocNumber(context, docNumber)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrDocNumberAlreadyExists
	}

	account := &model.Account{DocNumber: docNumber}
	if err := uc.repo.Create(context, account); err != nil {
		return nil, err
	}
	return account, nil
}

func (uc *AccountUsecase) GetById(context context.Context, id uint) (*model.Account, error) {
	logging.Debug("getting account by id: %d", id)

	// FindByID returns repository.ErrNotFound when the account does not exist.
	return toAccountResult(uc.repo.FindByID(context, id))
}

// GetByIdForUpdate returns the account and locks its row until the
// surrounding transaction ends, so concurrent writers on the same account run
// one at a time. Call it inside repository.Transactor.WithinTransaction.
func (uc *AccountUsecase) GetByIdForUpdate(ctx context.Context, id uint) (*model.Account, error) {
	logging.Debug("getting account by id for update: %d", id)
	return toAccountResult(uc.repo.FindByIDForUpdate(ctx, id))
}

func toAccountResult(account *model.Account, err error) (*model.Account, error) {
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrAccountNotFound
	}
	if err != nil {
		return nil, err
	}
	return account, nil
}

// normalizeDocNumber removes the mask and uppercases the document number
// (e.g. "529.982.247-25" -> "52998224725", "12.abc.345/01de-35" -> "12ABC34501DE35")
// and accepts it only when it is a valid CPF (11 digits) or a valid CNPJ
// (14 characters, numeric or alphanumeric).
func normalizeDocNumber(docNumber string) (string, error) {
	document := normalizeDocument(docNumber)
	if isValidCPF(document) || isValidCNPJ(document) {
		return document, nil
	}
	return "", ErrInvalidDocNumber
}
