package db_test

import (
	"database/sql/driver"
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/dkasemodel/account/src/infra/shared/config"
	"github.com/dkasemodel/account/src/infra/shared/db"
	"github.com/dkasemodel/account/src/infra/shared/logging"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var errDB = errors.New("connection refused")

const (
	seedInsertSQL = `INSERT INTO "operation_types" ("created_at","updated_at","deleted_at","description","type","id") VALUES ($1,$2,$3,$4,$5,$6),($7,$8,$9,$10,$11,$12),($13,$14,$15,$16,$17,$18),($19,$20,$21,$22,$23,$24) ON CONFLICT ("id") DO UPDATE SET "description"="excluded"."description","type"="excluded"."type","updated_at"="excluded"."updated_at","deleted_at"="excluded"."deleted_at" RETURNING "id"`
	setvalSQL     = `SELECT setval(pg_get_serial_sequence('operation_types', 'id'),`
)

func TestMain(m *testing.M) {
	logging.Initialize()
	os.Exit(m.Run())
}

// anySQL is the pattern of the catch-all expectations from expectSchemaCreation.
const anySQL = "."

// matcher is sqlmock's regexp matcher, except that the catch-all pattern never
// matches the seed statements, so those must meet their own expectations.
var matcher = sqlmock.QueryMatcherFunc(func(expected, actual string) error {
	if expected == anySQL && strings.Contains(actual, "operation_types") && !strings.Contains(actual, "CREATE") &&
		!strings.Contains(actual, "information_schema") {
		return errors.New("seed statements need an explicit expectation")
	}
	return sqlmock.QueryMatcherRegexp.Match(expected, actual)
})

// newMock returns a mock that expects the connection ping, matches the
// following expectations in any order, and a PostgreSQL dialector on top of it.
func newMock(t *testing.T) (sqlmock.Sqlmock, gorm.Dialector) {
	t.Helper()
	sqlDB, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true), sqlmock.QueryMatcherOption(matcher))
	if err != nil {
		t.Fatalf("creating sqlmock: %v", err)
	}
	t.Cleanup(func() { sqlDB.Close() })
	mock.ExpectPing()
	mock.MatchExpectationsInOrder(false)
	return mock, postgres.New(postgres.Config{Conn: sqlDB})
}

// expectSchemaCreation accepts up to n queries and statements of any kind.
// Queries return a single row with 0, which the migrator reads as
// "table/index/constraint does not exist", so AutoMigrate creates the whole
// schema. Expectations added before this call match first.
func expectSchemaCreation(mock sqlmock.Sqlmock, n int) {
	for range n {
		mock.ExpectQuery(anySQL).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
		mock.ExpectExec(anySQL).WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectBegin()
		mock.ExpectCommit()
	}
}

// seedArgs are the values the seed must upsert: the four operation types
// from the tech case, with fixed ids.
func seedArgs() []driver.Value {
	seed := []struct {
		id          uint
		description string
		kind        string
	}{
		{1, "Normal Purchase", "debit"},
		{2, "Purchase with installments", "debit"},
		{3, "Withdrawal", "debit"},
		{4, "Credit Voucher", "credit"},
	}
	args := make([]driver.Value, 0, 24)
	for _, ot := range seed {
		args = append(args, sqlmock.AnyArg(), sqlmock.AnyArg(), nil, ot.description, ot.kind, ot.id)
	}
	return args
}

func seedRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{"id"}).AddRow(1).AddRow(2).AddRow(3).AddRow(4)
}

func TestInitializeWith(t *testing.T) {
	for _, debug := range []bool{false, true} {
		name := map[bool]string{false: "migrates and seeds", true: "migrates and seeds with sql logging"}[debug]
		t.Run(name, func(t *testing.T) {
			previous := config.DEBUG
			config.DEBUG = debug
			t.Cleanup(func() { config.DEBUG = previous })

			mock, dialector := newMock(t)
			mock.ExpectQuery(regexp.QuoteMeta(seedInsertSQL)).WithArgs(seedArgs()...).WillReturnRows(seedRows())
			mock.ExpectExec(regexp.QuoteMeta(setvalSQL)).WillReturnResult(sqlmock.NewResult(0, 1))
			expectSchemaCreation(mock, 200)

			database, err := db.InitializeWith(dialector)
			if err != nil {
				t.Fatalf("InitializeWith() error = %v", err)
			}
			if database == nil {
				t.Fatal("InitializeWith() returned a nil db")
			}
		})
	}

	t.Run("connection fails", func(t *testing.T) {
		sqlDB, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
		if err != nil {
			t.Fatalf("creating sqlmock: %v", err)
		}
		t.Cleanup(func() { sqlDB.Close() })
		mock.ExpectPing().WillReturnError(errDB)

		_, err = db.InitializeWith(postgres.New(postgres.Config{Conn: sqlDB}))
		if err == nil || !strings.Contains(err.Error(), "connecting to database") {
			t.Fatalf("InitializeWith() error = %v, want a connection error", err)
		}
	})

	t.Run("migration fails", func(t *testing.T) {
		mock, dialector := newMock(t)
		for range 20 {
			mock.ExpectQuery(anySQL).WillReturnError(errDB)
			mock.ExpectExec(anySQL).WillReturnError(errDB)
		}

		_, err := db.InitializeWith(dialector)
		if !errors.Is(err, errDB) || !strings.Contains(err.Error(), "migrating database schema") {
			t.Fatalf("InitializeWith() error = %v, want a migration error", err)
		}
	})

	t.Run("seed upsert fails", func(t *testing.T) {
		mock, dialector := newMock(t)
		mock.ExpectQuery(regexp.QuoteMeta(seedInsertSQL)).WillReturnError(errDB)
		mock.ExpectRollback()
		expectSchemaCreation(mock, 200)

		_, err := db.InitializeWith(dialector)
		if !errors.Is(err, errDB) || !strings.Contains(err.Error(), "seeding operation types") {
			t.Fatalf("InitializeWith() error = %v, want a seed error", err)
		}
	})

	t.Run("sequence update fails", func(t *testing.T) {
		mock, dialector := newMock(t)
		mock.ExpectQuery(regexp.QuoteMeta(seedInsertSQL)).WillReturnRows(seedRows())
		mock.ExpectExec(regexp.QuoteMeta(setvalSQL)).WillReturnError(errDB)
		mock.ExpectRollback()
		expectSchemaCreation(mock, 200)

		_, err := db.InitializeWith(dialector)
		if !errors.Is(err, errDB) || !strings.Contains(err.Error(), "seeding operation types") {
			t.Fatalf("InitializeWith() error = %v, want a seed error", err)
		}
	})
}

// TestInitializeWithUnreachableDatabase covers Initialize and the DSN it
// builds from config, for both SSL modes.
func TestInitializeWithUnreachableDatabase(t *testing.T) {
	saved := []any{config.DB_HOST, config.DB_PORT, config.DB_USER, config.DB_PASSWORD, config.DB_NAME, config.DB_SSL}
	t.Cleanup(func() {
		config.DB_HOST, config.DB_PORT, config.DB_USER = saved[0].(string), saved[1].(int), saved[2].(string)
		config.DB_PASSWORD, config.DB_NAME, config.DB_SSL = saved[3].(string), saved[4].(string), saved[5].(bool)
	})
	// Port 1 is never a PostgreSQL server, so the connection is refused at once.
	// The password is set because an empty one shifts the DSN values: pgx then
	// reads "dbname=banking" as the password.
	config.DB_HOST, config.DB_PORT, config.DB_USER = "127.0.0.1", 1, "app"
	config.DB_PASSWORD, config.DB_NAME = "secret", "banking"

	for _, ssl := range []bool{false, true} {
		config.DB_SSL = ssl
		_, err := db.Initialize()
		if err == nil {
			t.Fatalf("Initialize() with DB_SSL=%v succeeded, want a connection error", ssl)
		}
		for _, want := range []string{"connecting to database 127.0.0.1:1", "user=app", "database=banking"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("Initialize() with DB_SSL=%v error = %v, want it to contain %q", ssl, err, want)
			}
		}
	}
}
