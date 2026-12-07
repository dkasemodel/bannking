package persistence_test

import (
	"context"
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/dkasemodel/account/src/domain/model"
	"github.com/dkasemodel/account/src/domain/repository"
	"github.com/dkasemodel/account/src/infra/persistence"
	"github.com/shopspring/decimal"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

var errDB = errors.New("connection refused")

// newMockDB opens GORM with the PostgreSQL dialect on a mocked connection.
// Every expectation must be met by the end of the test.
func newMockDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("creating sqlmock: %v", err)
	}
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	})
	if err != nil {
		t.Fatalf("opening gorm: %v", err)
	}
	t.Cleanup(func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet sql expectations: %v", err)
		}
		sqlDB.Close()
	})
	return db, mock
}

func q(sql string) string { return regexp.QuoteMeta(sql) }

var accountColumns = []string{"id", "created_at", "updated_at", "deleted_at", "doc_number"}

func TestAccountRepositoryCreate(t *testing.T) {
	t.Run("inserts and fills the id", func(t *testing.T) {
		db, mock := newMockDB(t)
		mock.ExpectBegin()
		mock.ExpectQuery(q(`INSERT INTO "accounts" ("created_at","updated_at","deleted_at","doc_number") VALUES ($1,$2,$3,$4) RETURNING "id"`)).
			WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), nil, "52998224725").
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(11))
		mock.ExpectCommit()

		account := &model.Account{DocNumber: "52998224725"}
		if err := persistence.NewAccountRepository(db).Create(context.Background(), account); err != nil {
			t.Fatalf("Create() error = %v", err)
		}
		if account.ID != 11 {
			t.Errorf("ID = %d, want 11", account.ID)
		}
	})

	t.Run("returns the database error", func(t *testing.T) {
		db, mock := newMockDB(t)
		mock.ExpectBegin()
		mock.ExpectQuery(q(`INSERT INTO "accounts"`)).WillReturnError(errDB)
		mock.ExpectRollback()

		err := persistence.NewAccountRepository(db).Create(context.Background(), &model.Account{DocNumber: "52998224725"})
		if !errors.Is(err, errDB) {
			t.Fatalf("Create() error = %v, want %v", err, errDB)
		}
	})
}

func TestAccountRepositoryFind(t *testing.T) {
	const (
		findSQL      = `SELECT * FROM "accounts" WHERE "id" = $1 AND "accounts"."deleted_at" IS NULL LIMIT $2`
		findForUpSQL = `SELECT * FROM "accounts" WHERE "id" = $1 AND "accounts"."deleted_at" IS NULL LIMIT $2 FOR UPDATE`
	)

	finders := []struct {
		name    string
		pattern string
		find    func(repository.AccountRepository, uint) (*model.Account, error)
	}{
		// "$" anchors FindByID so it would not match a query ending in FOR UPDATE.
		{"FindByID", q(findSQL) + "$", func(r repository.AccountRepository, id uint) (*model.Account, error) {
			return r.FindByID(context.Background(), id)
		}},
		{"FindByIDForUpdate", q(findForUpSQL), func(r repository.AccountRepository, id uint) (*model.Account, error) {
			return r.FindByIDForUpdate(context.Background(), id)
		}},
	}

	for _, f := range finders {
		pattern := f.pattern

		t.Run(f.name+" found", func(t *testing.T) {
			db, mock := newMockDB(t)
			mock.ExpectQuery(pattern).WithArgs(uint(3), 1).
				WillReturnRows(sqlmock.NewRows(accountColumns).AddRow(3, nil, nil, nil, "52998224725"))

			got, err := f.find(persistence.NewAccountRepository(db), 3)
			if err != nil {
				t.Fatalf("error = %v", err)
			}
			if got.ID != 3 || got.DocNumber != "52998224725" {
				t.Errorf("account = %+v", got)
			}
		})

		t.Run(f.name+" not found", func(t *testing.T) {
			db, mock := newMockDB(t)
			mock.ExpectQuery(pattern).WillReturnRows(sqlmock.NewRows(accountColumns))

			got, err := f.find(persistence.NewAccountRepository(db), 3)
			if !errors.Is(err, repository.ErrNotFound) || got != nil {
				t.Fatalf("got %v, %v; want nil, ErrNotFound", got, err)
			}
		})

		t.Run(f.name+" database error", func(t *testing.T) {
			db, mock := newMockDB(t)
			mock.ExpectQuery(pattern).WillReturnError(errDB)

			got, err := f.find(persistence.NewAccountRepository(db), 3)
			if !errors.Is(err, errDB) || got != nil {
				t.Fatalf("got %v, %v; want nil, %v", got, err, errDB)
			}
		})
	}
}

func TestAccountRepositoryExistsByDocNumber(t *testing.T) {
	const existsSQL = `SELECT COUNT("id") FROM "accounts" WHERE "doc_number" = $1 AND "accounts"."deleted_at" IS NULL`

	tests := []struct {
		name    string
		count   int64
		err     error
		want    bool
		wantErr error
	}{
		{"exists", 1, nil, true, nil},
		{"does not exist", 0, nil, false, nil},
		{"database error", 0, errDB, false, errDB},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := newMockDB(t)
			expect := mock.ExpectQuery(q(existsSQL)).WithArgs("52998224725")
			if tt.err != nil {
				expect.WillReturnError(tt.err)
			} else {
				expect.WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(tt.count))
			}

			got, err := persistence.NewAccountRepository(db).ExistsByDocNumber(context.Background(), "52998224725")
			if !errors.Is(err, tt.wantErr) || got != tt.want {
				t.Fatalf("got %v, %v; want %v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestOperationTypeRepositoryGetById(t *testing.T) {
	const getSQL = `SELECT * FROM "operation_types" WHERE "id" = $1 AND "operation_types"."deleted_at" IS NULL LIMIT $2`
	columns := []string{"id", "created_at", "updated_at", "deleted_at", "description", "type"}

	t.Run("found", func(t *testing.T) {
		db, mock := newMockDB(t)
		mock.ExpectQuery(q(getSQL)).WithArgs(uint(3), 1).
			WillReturnRows(sqlmock.NewRows(columns).AddRow(3, nil, nil, nil, "Withdrawal", "debit"))

		got, err := persistence.NewOperationTypeRepository(db).GetById(context.Background(), 3)
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		if got.ID != 3 || got.Description != "Withdrawal" || got.Type != model.OperationKindDebit {
			t.Errorf("operation type = %+v", got)
		}
	})

	t.Run("not found returns nil without error", func(t *testing.T) {
		db, mock := newMockDB(t)
		mock.ExpectQuery(q(getSQL)).WillReturnRows(sqlmock.NewRows(columns))

		got, err := persistence.NewOperationTypeRepository(db).GetById(context.Background(), 3)
		if err != nil || got != nil {
			t.Fatalf("got %v, %v; want nil, nil", got, err)
		}
	})

	t.Run("database error", func(t *testing.T) {
		db, mock := newMockDB(t)
		mock.ExpectQuery(q(getSQL)).WillReturnError(errDB)

		got, err := persistence.NewOperationTypeRepository(db).GetById(context.Background(), 3)
		if !errors.Is(err, errDB) || got != nil {
			t.Fatalf("got %v, %v; want nil, %v", got, err, errDB)
		}
	})
}

func TestTransactionRepositoryCreate(t *testing.T) {
	db, mock := newMockDB(t)
	mock.ExpectBegin()
	mock.ExpectQuery(q(`INSERT INTO "transactions" ("created_at","updated_at","deleted_at","account_id","operation_type_id","amount") VALUES ($1,$2,$3,$4,$5,$6) RETURNING "id"`)).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), nil, uint(1), uint(4), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(21))
	mock.ExpectCommit()

	transaction := &model.Transaction{AccountId: 1, OperationTypeId: 4, Amount: decimal.RequireFromString("12.5")}
	if err := persistence.NewTransactionRepository(db).Create(context.Background(), transaction); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if transaction.ID != 21 {
		t.Errorf("ID = %d, want 21", transaction.ID)
	}
}

func TestTransactionRepositoryGetBalanceByAccountId(t *testing.T) {
	const balanceSQL = `SELECT COALESCE(SUM(amount), 0) FROM "transactions" WHERE "account_id" = $1 AND "transactions"."deleted_at" IS NULL`

	t.Run("sum of amounts", func(t *testing.T) {
		db, mock := newMockDB(t)
		mock.ExpectQuery(q(balanceSQL)).WithArgs(uint(1)).
			WillReturnRows(sqlmock.NewRows([]string{"coalesce"}).AddRow("70.25"))

		got, err := persistence.NewTransactionRepository(db).GetBalanceByAccountId(context.Background(), 1)
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		if !got.Equal(decimal.RequireFromString("70.25")) {
			t.Errorf("balance = %s, want 70.25", got)
		}
	})

	t.Run("database error", func(t *testing.T) {
		db, mock := newMockDB(t)
		mock.ExpectQuery(q(balanceSQL)).WillReturnError(errDB)

		if _, err := persistence.NewTransactionRepository(db).GetBalanceByAccountId(context.Background(), 1); !errors.Is(err, errDB) {
			t.Fatalf("error = %v, want %v", err, errDB)
		}
	})
}

// insertAccountSQL is the statement Create runs. When it runs inside an open
// transaction GORM does not wrap it in a BEGIN/COMMIT of its own, so the
// expectations below prove the repository joined the transactor's transaction.
const insertAccountSQL = `INSERT INTO "accounts"`

func expectInsertAccount(mock sqlmock.Sqlmock, id int) {
	mock.ExpectQuery(q(insertAccountSQL)).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(id))
}

func TestTransactorWithinTransaction(t *testing.T) {
	t.Run("repository joins the transaction and it commits", func(t *testing.T) {
		db, mock := newMockDB(t)
		mock.ExpectBegin()
		expectInsertAccount(mock, 1)
		mock.ExpectCommit()

		repo := persistence.NewAccountRepository(db)
		err := persistence.NewTransactor(db).WithinTransaction(context.Background(), func(ctx context.Context) error {
			return repo.Create(ctx, &model.Account{DocNumber: "52998224725"})
		})
		if err != nil {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("rolls back when fn fails", func(t *testing.T) {
		db, mock := newMockDB(t)
		mock.ExpectBegin()
		expectInsertAccount(mock, 1)
		mock.ExpectRollback()

		repo := persistence.NewAccountRepository(db)
		err := persistence.NewTransactor(db).WithinTransaction(context.Background(), func(ctx context.Context) error {
			if err := repo.Create(ctx, &model.Account{DocNumber: "52998224725"}); err != nil {
				return err
			}
			return errDB
		})
		if !errors.Is(err, errDB) {
			t.Fatalf("error = %v, want %v", err, errDB)
		}
	})

	t.Run("nested call joins the open transaction", func(t *testing.T) {
		db, mock := newMockDB(t)
		mock.ExpectBegin() // only one BEGIN for both calls
		expectInsertAccount(mock, 1)
		expectInsertAccount(mock, 2)
		mock.ExpectCommit()

		repo := persistence.NewAccountRepository(db)
		transactor := persistence.NewTransactor(db)
		err := transactor.WithinTransaction(context.Background(), func(outer context.Context) error {
			if err := repo.Create(outer, &model.Account{DocNumber: "52998224725"}); err != nil {
				return err
			}
			return transactor.WithinTransaction(outer, func(inner context.Context) error {
				return repo.Create(inner, &model.Account{DocNumber: "11222333000181"})
			})
		})
		if err != nil {
			t.Fatalf("error = %v", err)
		}
	})
}
