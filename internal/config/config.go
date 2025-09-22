package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type VaultConfig struct {
	Address              string
	Token                string
	Timeout              time.Duration
	K8sAuthMethodEnabled bool
}

type ControllerConfig struct {
	MetricAddr              string
	EnableLeaderElection    bool
	SyncInterval            time.Duration
	MaxConcurrentReconciles int
}

type Config struct {
	Vault      VaultConfig
	Controller ControllerConfig
}

func LoadConfig() (*Config, error) {

	enableLeaderElection, err := strconv.ParseBool(getEnvOrDefault("ENABLE_LEADER_ELECTION", "true"))
	if err != nil {
		return nil, fmt.Errorf("invalid ENABLE_LEADER_ELECTION: %w", err)
	}

	syncInterval, err := time.ParseDuration(getEnvOrDefault("SYNC_INTERVAL", "30s"))

	if err != nil {
		return nil, fmt.Errorf("invalid SYNC_INTERVAL: %w", err)
	}

	maxConcurrentReconciles, err := strconv.Atoi(getEnvOrDefault("MAX_CONCURRENT_RECONCILES", "1"))
	if err != nil {
		return nil, fmt.Errorf("invalid MAX_CONCURRENT_RECONCILES: %w", err)
	}

	vaultTimeout, err := time.ParseDuration(getEnvOrDefault("VAULT_TIMEOUT", "30s"))
	if err != nil {
		return nil, fmt.Errorf("invalid VAULT_TIMEOUT: %w", err)
	}

	K8sAuthMethodEnabled, err := strconv.ParseBool(getEnvOrDefault("K8S_AUTH_METHOD_ENABLED", "false"))
	if err != nil {
		return nil, fmt.Errorf("invalid K8S_AUTH_METHOD_ENABLED: %w", err)
	}

	vaultToken := getEnvOrDefault("VAULT_TOKEN", "")

	return &Config{
		Vault: VaultConfig{
			Address:              getEnvOrDefault("VAULT_ADDR", "http://vault.vault.svc.cluster.local:8200"),
			Token:                vaultToken,
			Timeout:              vaultTimeout,
			K8sAuthMethodEnabled: K8sAuthMethodEnabled,
		},
		Controller: ControllerConfig{
			MetricAddr:              getEnvOrDefault("METRICS_ADDR", ":8080"),
			EnableLeaderElection:    enableLeaderElection,
			SyncInterval:            syncInterval,
			MaxConcurrentReconciles: maxConcurrentReconciles,
		},
	}, nil

}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
