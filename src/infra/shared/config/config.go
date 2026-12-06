package config

import (
	"fmt"
	"os"
	"strconv"

	_ "github.com/joho/godotenv/autoload"
)

const (
	ENV_DEBUG string = "DEBUG"

	error_integer_parse string = "could not parse %s, permited int value, got %v: %w"
	error_bool_parse    string = "could not parse %s, permited bool value, got %v: %w"
)

var (
	DEBUG = false

	DB_HOST      = "localhost"
	DB_PORT      = 5432
	DB_USER      = "postgres"
	DB_PASSWORD  = ""
	DB_NAME      = ""
	DB_SSL       = false
	DB_TIME_ZONE = "America/Sao_Paulo"
)

func Load() error {
	if err := loadDebugEnv(); err != nil {
		return err
	}
	return loadDbEnv()
}

func loadDebugEnv() error {
	debugString := os.Getenv(ENV_DEBUG)
	if debugString == "" {
		return nil
	}
	debug, err := strconv.ParseBool(debugString)
	if err != nil {
		return fmt.Errorf("invalid %s value %q: %w", ENV_DEBUG, debugString, err)
	}
	DEBUG = debug
	return nil
}

func loadDbEnv() error {
	loadStringEnv(&DB_HOST, "DB_HOST")
	loadStringEnv(&DB_USER, "DB_USER")
	loadStringEnv(&DB_PASSWORD, "DB_PASSWORD")
	loadStringEnv(&DB_NAME, "DB_NAME")
	loadStringEnv(&DB_TIME_ZONE, "DB_TIME_ZONE")
	if err := convertIntEnvWithDefault(&DB_PORT, "DB_PORT", DB_PORT); err != nil {
		return err
	}
	return convertBoolEnv(&DB_SSL, "DB_SSL")
}

func loadStringEnv(env *string, envName string) {
	if value := os.Getenv(envName); value != "" {
		*env = value
	}
}

func convertBoolEnv(env *bool, envName string) error {
	if envString := os.Getenv(envName); envString != "" {
		var err error
		if *env, err = strconv.ParseBool(envString); err != nil {
			return fmt.Errorf(error_bool_parse, envName, envString, err)
		}
	}
	return nil
}

func convertIntEnv(env *int, envName string) error {
	if envString := os.Getenv(envName); envString != "" {
		var err error
		if *env, err = strconv.Atoi(envString); err != nil {
			return fmt.Errorf(error_integer_parse, envName, envString, err)
		}
	}
	return nil
}

func convertIntEnvWithDefault(env *int, envName string, fallback int) error {
	envString := getEnvWithDefault(envName, fallback)
	var err error
	if *env, err = strconv.Atoi(envString); err != nil {
		return fmt.Errorf(error_integer_parse, envName, envString, err)
	}
	return nil
}

func getEnvWithDefault(key string, defaultValue int) string {
	value, exists := os.LookupEnv(key)
	if !exists || value == "" {
		return fmt.Sprintf("%v", defaultValue)
	}
	return value
}
