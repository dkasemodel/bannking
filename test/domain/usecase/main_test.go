package usecase_test

import (
	"errors"
	"fmt"
	"os"
	"testing"

	"github.com/dkasemodel/account/src/infra/shared/logging"
)

var errDB = errors.New("connection refused")

// TestMain initializes the package logger, which main normally does, because
// every usecase logs through it. It also prepares the integration environment:
// a no-op for unit runs, a PostgreSQL container under the integration tag.
func TestMain(m *testing.M) {
	logging.Initialize()

	teardown, err := setupIntegrationEnv()
	if err != nil {
		fmt.Fprintf(os.Stderr, "setting up integration environment: %v\n", err)
		os.Exit(1)
	}
	code := m.Run()
	teardown()
	os.Exit(code)
}
