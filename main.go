package main

import (
	"log"
	"net/http"

	"github.com/dkasemodel/account/src/application/router"
	"github.com/dkasemodel/account/src/infra/shared/config"
	"github.com/dkasemodel/account/src/infra/shared/db"
	"github.com/dkasemodel/account/src/infra/shared/logging"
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

	log.Fatal(http.ListenAndServe(":8080", router.New(database)))
}
