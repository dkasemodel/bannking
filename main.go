package main

import (
	"log"
	"net/http"

	"github.com/dkasemodel/account/src/application/controller"
	"github.com/dkasemodel/account/src/domain/usecase"
	"github.com/dkasemodel/account/src/infra/persistence"
	"github.com/dkasemodel/account/src/infra/shared/config"
	"github.com/dkasemodel/account/src/infra/shared/db"
	"github.com/dkasemodel/account/src/infra/shared/logging"
	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func init() {
	err := config.Load()
	logging.Initialize()
	if err != nil {
		logging.Fatal("could not be possible to load configuration: %v", err)
	}
}

func main() {
	logging.Debug("initializing application")

	database, err := db.Initialize()
	if err != nil {
		logging.Fatal("could not be possible to initialize database: %v", err)
	}

	initializeRest(database)
}

func initializeRest(database *gorm.DB) {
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
	log.Fatal(http.ListenAndServe(":8080", r))
}
