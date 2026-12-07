//go:build integration

// Integration tests that need a running PostgreSQL (see
// development-environment/docker-compose.yaml). Run them with:
//
//	go test -tags integration -count=1 ./test/domain/usecase/
//
// The connection defaults to the docker-compose values and can be changed with
// the DB_HOST, DB_PORT, DB_USER and DB_PASSWORD environment variables. The
// test drops and recreates its own database (integrationDBName) on every run,
// so it never touches the application database.
package usecase_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"sync"
	"testing"

	"github.com/dkasemodel/account/src/domain/model"
	"github.com/dkasemodel/account/src/domain/usecase"
	"github.com/dkasemodel/account/src/infra/persistence"
	"github.com/dkasemodel/account/src/infra/shared/config"
	"github.com/dkasemodel/account/src/infra/shared/db"
	"github.com/dkasemodel/account/src/infra/shared/logging"
	"github.com/shopspring/decimal"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

const (
	integrationDBName = "account_integration_test"

	// Operation type ids from the seed (src/infra/shared/db/seed.go).
	operationWithdrawal    = 3
	operationCreditVoucher = 4
)

// setupIntegrationDB recreates integrationDBName and opens it through
// db.Initialize, so the schema and seed are the application's own.
func setupIntegrationDB(t *testing.T) *gorm.DB {
	t.Helper()

	config.DB_HOST = envOr("DB_HOST", "localhost")
	config.DB_USER = envOr("DB_USER", "postgres")
	config.DB_PASSWORD = envOr("DB_PASSWORD", "postgres")
	port, err := strconv.Atoi(envOr("DB_PORT", "5432"))
	if err != nil {
		t.Fatalf("invalid DB_PORT: %v", err)
	}
	config.DB_PORT = port
	config.DB_SSL = false
	logging.Initialize()

	admin, err := gorm.Open(postgres.Open(fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=postgres sslmode=disable",
		config.DB_HOST, config.DB_PORT, config.DB_USER, config.DB_PASSWORD,
	)), &gorm.Config{Logger: gormlogger.Default.LogMode(gormlogger.Silent)})
	if err != nil {
		t.Skipf("PostgreSQL not reachable on %s:%d: %v", config.DB_HOST, config.DB_PORT, err)
	}
	if err := admin.Exec("DROP DATABASE IF EXISTS " + integrationDBName + " WITH (FORCE)").Error; err != nil {
		t.Fatalf("dropping test database: %v", err)
	}
	if err := admin.Exec("CREATE DATABASE " + integrationDBName).Error; err != nil {
		t.Fatalf("creating test database: %v", err)
	}
	closeDB(t, admin)

	config.DB_NAME = integrationDBName
	database, err := db.Initialize()
	if err != nil {
		t.Fatalf("initializing test database: %v", err)
	}
	t.Cleanup(func() { closeDB(t, database) })
	return database
}

func TestTransactionUsecaseCreate_ConcurrentWithdrawalsDoNotOverdraw(t *testing.T) {
	database := setupIntegrationDB(t)
	ctx := context.Background()

	accountUsecase := usecase.NewAccountUsecase(persistence.NewAccountRepository(database))
	transactionUsecase := usecase.NewTransactionUsecase(
		persistence.NewTransactionRepository(database),
		persistence.NewTransactor(database),
		accountUsecase,
		usecase.NewOperationTypeUsecase(persistence.NewOperationTypeRepository(database)),
	)

	account, err := accountUsecase.Create(ctx, &model.CreateAccountRequest{DocNumber: "52998224725"})
	if err != nil {
		t.Fatalf("creating account: %v", err)
	}
	if _, err := transactionUsecase.Create(ctx, &model.CreateTransactionRequest{
		AccountId:       uint64(account.ID),
		OperationTypeId: operationCreditVoucher,
		Amount:          decimal.RequireFromString("100"),
	}); err != nil {
		t.Fatalf("crediting account: %v", err)
	}

	// 10 withdrawals of 30 against a balance of 100: only 3 fit.
	const withdrawals = 10
	withdrawAmount := decimal.RequireFromString("30")

	var (
		wg        sync.WaitGroup
		start     = make(chan struct{})
		errs      = make([]error, withdrawals)
		succeeded int
		rejected  int
	)
	for i := range withdrawals {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start // release every goroutine at once to maximize contention
			_, errs[i] = transactionUsecase.Create(ctx, &model.CreateTransactionRequest{
				AccountId:       uint64(account.ID),
				OperationTypeId: operationWithdrawal,
				Amount:          withdrawAmount,
			})
		}()
	}
	close(start)
	wg.Wait()

	for i, err := range errs {
		switch {
		case err == nil:
			succeeded++
		case errors.Is(err, usecase.ErrNotEnoughCredit):
			rejected++
		default:
			t.Errorf("withdrawal %d: unexpected error: %v", i, err)
		}
	}
	if succeeded != 3 || rejected != withdrawals-3 {
		t.Errorf("succeeded = %d, rejected = %d, want 3 and %d", succeeded, rejected, withdrawals-3)
	}

	var balance decimal.Decimal
	if err := database.Model(&model.Transaction{}).
		Where("account_id = ?", account.ID).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&balance).Error; err != nil {
		t.Fatalf("reading balance: %v", err)
	}
	if want := decimal.RequireFromString("10"); !balance.Equal(want) {
		t.Errorf("final balance = %s, want %s", balance, want)
	}
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func closeDB(t *testing.T, database *gorm.DB) {
	t.Helper()
	sqlDB, err := database.DB()
	if err != nil {
		t.Errorf("getting sql.DB: %v", err)
		return
	}
	if err := sqlDB.Close(); err != nil {
		t.Errorf("closing database: %v", err)
	}
}
