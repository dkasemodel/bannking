package controller

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/dkasemodel/account/src/domain/model"
	"github.com/dkasemodel/account/src/domain/usecase"
	"github.com/dkasemodel/account/src/infra/shared/logging"
	"github.com/go-chi/chi/v5"
)

type IAccountController interface {
	Routes() chi.Router
}

type AccountController struct {
	usecase usecase.IAccountUsecase
}

func NewAccountController(uc *usecase.AccountUsecase) *AccountController {
	logging.Debug("creating account_controller...")
	return &AccountController{
		usecase: uc,
	}
}

func (c *AccountController) Routes() chi.Router {
	router := chi.NewRouter()
	router.Post("/", c.create)
	router.Get("/{id}", c.get)
	return router
}

func (c *AccountController) create(resp http.ResponseWriter, req *http.Request) {
	var data model.CreateAccountRequest
	if err := json.NewDecoder(req.Body).Decode(&data); err != nil || data.DocNumber == "" {
		http.Error(resp, "invalid document number", http.StatusBadRequest)
		return
	}
	account, err := c.usecase.Create(req.Context(), &data)
	if errors.Is(err, usecase.ErrInvalidDocNumber) || errors.Is(err, usecase.ErrDocNumberAlreadyExists) {
		http.Error(resp, err.Error(), http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(resp, err.Error(), http.StatusInternalServerError)
		return
	}
	resp.Header().Set("Content-Type", "application/json")
	resp.WriteHeader(http.StatusCreated)
	json.NewEncoder(resp).Encode(account)
}

func (c *AccountController) get(resp http.ResponseWriter, req *http.Request) {
	accountIdParam := chi.URLParam(req, "id")
	// bitSize 0 parses to the platform's uint size, so the conversion below cannot overflow.
	accountId, err := strconv.ParseUint(accountIdParam, 10, 0)
	if err != nil {
		http.Error(resp, "invalid account id", http.StatusBadRequest)
		return
	}
	account, err := c.usecase.GetById(req.Context(), uint(accountId))
	if err != nil {
		if errors.Is(err, usecase.ErrAccountNotFound) {
			resp.WriteHeader(http.StatusNoContent)
			return
		}
		http.Error(resp, err.Error(), http.StatusInternalServerError)
		return
	}
	resp.Header().Set("Content-Type", "application/json")
	json.NewEncoder(resp).Encode(account)
}
