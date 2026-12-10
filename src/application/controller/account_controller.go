package controller

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/dkasemodel/account/src/domain/model"
	"github.com/dkasemodel/account/src/domain/usecase"
	"github.com/dkasemodel/account/src/infra/shared/logging"
	"github.com/dkasemodel/account/src/infra/shared/web"
	"github.com/go-chi/chi/v5"
)

var errInvalidAccountId = errors.New("invalid account id")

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

// create godoc
//
//	@Summary		Create an account
//	@Description	Creates an account for a CPF (11 digits) or CNPJ (14 characters, alphanumeric format included). The document number may be masked; it is normalized before validation.
//	@Tags			accounts
//	@Accept			json
//	@Produce		json
//	@Param			request	body		model.CreateAccountRequest	true	"Account to create"
//	@Success		201		{object}	model.ResponseAccount
//	@Header			201		{string}	Location	"URI of the created account"
//	@Failure		400		{object}	object{message=string}	"Invalid body, invalid document number or document number already registered"
//	@Failure		500		{object}	object{message=string}	"Unexpected error"
//	@Router			/accounts [post]
func (c *AccountController) create(resp http.ResponseWriter, req *http.Request) {
	var data model.CreateAccountRequest
	if err := json.NewDecoder(req.Body).Decode(&data); err != nil || data.DocNumber == "" {
		logging.Error("invalid request body: %v", err)
		web.WriteErrorResponse(resp, http.StatusBadRequest, usecase.ErrInvalidDocNumber)
		return
	}
	account, err := c.usecase.Create(req.Context(), &data)
	if errors.Is(err, usecase.ErrInvalidDocNumber) || errors.Is(err, usecase.ErrDocNumberAlreadyExists) {
		logging.Warn("create account: %v", err)
		web.WriteErrorResponse(resp, http.StatusBadRequest, err)
		return
	}
	if err != nil {
		logging.Error("error creating account: %v", err)
		web.WriteErrorResponse(resp, http.StatusInternalServerError, err)
		return
	}
	web.WriteJsonResponse(resp, http.StatusCreated, model.ResponseAccount{ID: account.ID, DocNumber: account.DocNumber}, fmt.Sprintf("/accounts/%d", account.ID))
}

// get godoc
//
//	@Summary		Get an account
//	@Description	Returns the account with the given ID.
//	@Tags			accounts
//	@Produce		json
//	@Param			id	path		integer	true	"Account ID"	minimum(1)
//	@Success		200	{object}	model.ResponseAccount
//	@Success		204	"Account not found"
//	@Failure		400	{object}	object{message=string}	"Invalid account ID"
//	@Failure		500	{object}	object{message=string}	"Unexpected error"
//	@Router			/accounts/{id} [get]
func (c *AccountController) get(resp http.ResponseWriter, req *http.Request) {
	accountIdParam := chi.URLParam(req, "id")
	// bitSize 0 parses to the platform's uint size, so the conversion below cannot overflow.
	accountId, err := strconv.ParseUint(accountIdParam, 10, 0)
	if err != nil {
		logging.Warn("invalid account_id: %v", err)
		web.WriteErrorResponse(resp, http.StatusBadRequest, errInvalidAccountId)
		return
	}
	account, err := c.usecase.GetById(req.Context(), uint(accountId))
	if err != nil {
		if errors.Is(err, usecase.ErrAccountNotFound) {
			logging.Warn("account not found for id: %d", accountId)
			resp.WriteHeader(http.StatusNoContent)
			return
		}
		logging.Error("error getting account %d: %v", accountId, err)
		web.WriteErrorResponse(resp, http.StatusInternalServerError, err)
		return
	}
	web.WriteJsonResponse(resp, http.StatusOK, model.ResponseAccount{ID: account.ID, DocNumber: account.DocNumber}, "")
}
