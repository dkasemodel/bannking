package router

import (
	"net/http"

	"github.com/dkasemodel/account/src/application/controller"
	"github.com/dkasemodel/account/src/domain/usecase"
	"github.com/dkasemodel/account/src/infra/persistence"
	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

// New wires repositories, usecases and controllers and mounts them on a chi router.
func New(database *gorm.DB) http.Handler {
	accountRepository := persistence.NewAccountRepository(database)
	accountUsecase := usecase.NewAccountUsecase(accountRepository)
	accountController := controller.NewAccountController(accountUsecase)

	operationRepository := persistence.NewOperationTypeRepository(database)
	operationTypeUsecase := usecase.NewOperationTypeUsecase(operationRepository)

	transactionRepository := persistence.NewTransactionRepository(database)
	transactor := persistence.NewTransactor(database)
	transactionUsecase := usecase.NewTransactionUsecase(transactionRepository, transactor, accountUsecase, operationTypeUsecase)
	transactionController := controller.NewTransactionController(transactionUsecase)

	r := chi.NewRouter()
	r.Mount("/accounts", accountController.Routes())
	r.Mount("/transactions", transactionController.Routes())
	return r
}
