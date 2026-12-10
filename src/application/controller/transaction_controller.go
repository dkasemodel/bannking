package controller

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/dkasemodel/account/src/domain/model"
	"github.com/dkasemodel/account/src/domain/usecase"
	"github.com/dkasemodel/account/src/infra/shared/logging"
	"github.com/dkasemodel/account/src/infra/shared/web"
	"github.com/go-chi/chi/v5"
)

type ITransactionController interface {
	Routes() chi.Router
}

type TransactionController struct {
	usecase usecase.ITransactionUsecase
}

func NewTransactionController(uc *usecase.TransactionUsecase) *TransactionController {
	logging.Debug("creating transaction_controller...")
	return &TransactionController{
		usecase: uc,
	}
}

func (c *TransactionController) Routes() chi.Router {
	router := chi.NewRouter()
	router.Post("/", c.create)
	return router
}

// create godoc
//
//	@Summary		Create a transaction
//	@Description	Posts a transaction against an account. Send a positive amount: it is stored negative for debit operation types and positive for credit ones. Debits are rejected when the account balance is not enough.
//	@Tags			transactions
//	@Accept			json
//	@Produce		json
//	@Param			request	body		model.CreateTransactionRequest	true	"Transaction to create"
//	@Success		201		{object}	model.ResponseTransaction
//	@Failure		400		{object}	object{message=string}	"Account or operation type not found (an unparseable body returns plain text)"
//	@Failure		422		{object}	object{message=string}	"Not enough credit for the debit"
//	@Failure		500		{object}	object{message=string}	"Unexpected error"
//	@Router			/transactions [post]
func (c *TransactionController) create(resp http.ResponseWriter, req *http.Request) {
	var data model.CreateTransactionRequest
	if err := json.NewDecoder(req.Body).Decode(&data); err != nil {
		logging.Warn("invalid create transaction request: %v", err)
		web.WriteErrorResponse(resp, http.StatusBadRequest, err)
		return
	}
	transaction, err := c.usecase.Create(req.Context(), &data)
	if err != nil {
		if errors.Is(err, usecase.ErrAccountNotFound) || errors.Is(err, usecase.ErrOperationTypeNotFound) {
			logging.Warn("not found: %s", err.Error())
			web.WriteErrorResponse(resp, http.StatusBadRequest, err)
			return
		} else if errors.Is(err, usecase.ErrNotEnoughCredit) {
			logging.Warn("not enough credit: %v", err)
			web.WriteErrorResponse(resp, http.StatusUnprocessableEntity, err)
			return
		} else {
			logging.Error("error creating transaction: %v", err)
			web.WriteErrorResponse(resp, http.StatusInternalServerError, err)
			return
		}
	}
	// The relations are read instead of AccountId/OperationTypeId: they are the
	// source GORM copies the foreign keys from on create.
	web.WriteJsonResponse(resp, http.StatusCreated, model.ResponseTransaction{
		ID:              transaction.ID,
		AccountId:       transaction.Account.ID,
		OperationTypeId: transaction.OperationType.ID,
		Amount:          float64(transaction.Amount.InexactFloat64()),
	}, "")
}
