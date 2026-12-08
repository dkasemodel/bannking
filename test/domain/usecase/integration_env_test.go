//go:build !integration

package usecase_test

// setupIntegrationEnv is a no-op for unit runs: no container is started.
func setupIntegrationEnv() (func(), error) {
	return func() {}, nil
}
