//go:build integration

package usecase_test

import (
	"context"
	"fmt"
	"time"

	"github.com/dkasemodel/account/src/infra/shared/config"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

const (
	postgresImage    = "postgres:16-alpine"
	postgresUser     = "postgres"
	postgresPassword = "postgres"
)

// setupIntegrationEnv starts a throwaway PostgreSQL container for the whole
// package run and points the config package at it. The returned teardown
// terminates the container.
func setupIntegrationEnv() (func(), error) {
	ctx := context.Background()

	container, err := tcpostgres.Run(ctx, postgresImage,
		tcpostgres.WithUsername(postgresUser),
		tcpostgres.WithPassword(postgresPassword),
		tcpostgres.BasicWaitStrategies(),
	)
	if err != nil {
		if container != nil {
			_ = testcontainers.TerminateContainer(container)
		}
		return nil, fmt.Errorf("starting %s container: %w", postgresImage, err)
	}

	host, err := container.Host(ctx)
	if err != nil {
		_ = testcontainers.TerminateContainer(container)
		return nil, fmt.Errorf("getting container host: %w", err)
	}
	port, err := container.MappedPort(ctx, "5432/tcp")
	if err != nil {
		_ = testcontainers.TerminateContainer(container)
		return nil, fmt.Errorf("getting container port: %w", err)
	}

	config.DB_HOST = host
	config.DB_PORT = int(port.Num())
	config.DB_USER = postgresUser
	config.DB_PASSWORD = postgresPassword
	config.DB_SSL = false

	return func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_ = testcontainers.TerminateContainer(container, testcontainers.StopContext(ctx))
	}, nil
}
