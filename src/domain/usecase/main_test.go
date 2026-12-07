package usecase_test

import (
	"errors"
	"os"
	"testing"

	"github.com/dkasemodel/account/src/infra/shared/logging"
)

var errDB = errors.New("connection refused")

// TestMain initializes the package logger, which main normally does, because
// every usecase logs through it.
func TestMain(m *testing.M) {
	logging.Initialize()
	os.Exit(m.Run())
}
