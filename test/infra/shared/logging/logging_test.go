package logging_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/dkasemodel/account/src/infra/shared/config"
	"github.com/dkasemodel/account/src/infra/shared/logging"
)

// captureLogs points the logger at a buffer with config.DEBUG set to debug
// and restores the previous output and flag when the test ends.
func captureLogs(t *testing.T, debug bool) *bytes.Buffer {
	t.Helper()
	previousOutput, previousDebug := logging.LOG_OUTPUT, config.DEBUG
	t.Cleanup(func() {
		logging.LOG_OUTPUT, config.DEBUG = previousOutput, previousDebug
		logging.Initialize()
	})

	var buf bytes.Buffer
	logging.LOG_OUTPUT, config.DEBUG = &buf, debug
	logging.Initialize()
	return &buf
}

func TestLevelsWithDebugEnabled(t *testing.T) {
	buf := captureLogs(t, true)

	logging.Debug("debug %d", 1)
	logging.Info("info %s", "two")
	logging.Warn("warn %v", 3.5)
	logging.Error("error %q", "four")

	out := buf.String()
	for _, want := range []string{
		`level=DEBUG msg="debug 1"`,
		`level=INFO msg="info two"`,
		`level=WARN msg="warn 3.5"`,
		`level=ERROR msg="error \"four\""`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output %q does not contain %q", out, want)
		}
	}
}

func TestDebugIsHiddenWhenDebugDisabled(t *testing.T) {
	buf := captureLogs(t, false)

	logging.Debug("hidden")
	logging.Info("shown")

	out := buf.String()
	if strings.Contains(out, "hidden") {
		t.Errorf("debug message logged with DEBUG=false: %q", out)
	}
	if !strings.Contains(out, "shown") {
		t.Errorf("info message missing: %q", out)
	}
}

func TestFatalLogsAndPanics(t *testing.T) {
	buf := captureLogs(t, false)

	defer func() {
		recovered := recover()
		if recovered != "cannot start: boom" {
			t.Errorf("panic value = %v, want %q", recovered, "cannot start: boom")
		}
		if !strings.Contains(buf.String(), `level=ERROR msg="cannot start: boom"`) {
			t.Errorf("fatal message not logged: %q", buf.String())
		}
	}()
	logging.Fatal("cannot start: %s", "boom")
}
