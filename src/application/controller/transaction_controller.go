package controller

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/dkasemodel/account/src/domain/model"
	"github.com/dkasemodel/account/src/domain/usecase"
	"github.com/dkasemodel/account/src/infra/shared/logging"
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

func (c *TransactionController) create(resp http.ResponseWriter, req *http.Request) {
	var data model.CreateTransactionRequest
	if err := json.NewDecoder(req.Body).Decode(&data); err != nil {
		http.Error(resp, "invalid body", http.StatusBadRequest)
		return
	}
	transaction, err := c.usecase.Create(req.Context(), &data)
	if err != nil {
		if errors.Is(err, usecase.ErrAccountNotFound) || errors.Is(err, usecase.ErrOperationTypeNotFound) {
			http.Error(resp, err.Error(), http.StatusBadRequest)
			return
		} else if errors.Is(err, usecase.ErrNotEnoughCredit) {
			http.Error(resp, err.Error(), http.StatusUnprocessableEntity)
			return
		} else {
			http.Error(resp, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	resp.Header().Set("Content-Type", "application/json")
	resp.WriteHeader(http.StatusCreated)
	json.NewEncoder(resp).Encode(transaction)
}
