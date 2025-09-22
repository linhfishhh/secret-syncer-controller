package vault

import (
	"fmt"
	"log"
	"os"

	"github.com/hashicorp/vault/api"
	"github.com/linhfishhh/secret-syncer-controller/internal/config"
)

type Client struct {
	client *api.Client
	config *config.VaultConfig
}

func NewClient(cfg *config.VaultConfig) (*Client, error) {
	client, err := api.NewClient(&api.Config{
		Address: cfg.Address,
	})
	if err != nil {
		return nil, err
	}

	return &Client{
		client: client,
		config: cfg,
	}, nil
}

func (c *Client) TestConnection() error {
	_, err := c.client.Auth().Token().LookupSelf()
	if err != nil {
		return fmt.Errorf("failed to authenticate with Vault: %w", err)
	}
	return nil
}

func (c *Client) ReadSecret(path string, vaultRole string) (*SecretData, error) {

	if c.config.K8sAuthMethodEnabled {
		serviceAccountToken, err := os.ReadFile("/var/run/secrets/kubernetes.io/serviceaccount/token")
		if err != nil {
			log.Fatalf("unable to read SA token: %v", err)
		}

		if vaultRole == "" {
			return nil, fmt.Errorf("secret is not annotated with vault.io/vault-role")
		}

		data := map[string]interface{}{
			"role": vaultRole,
			"jwt":  string(serviceAccountToken),
		}

		secret, err := c.client.Logical().Write("auth/kubernetes/login", data)
		if err != nil {
			log.Fatalf("unable to login with Kubernetes auth: %v", err)
		}

		if secret == nil || secret.Auth == nil {
			log.Fatalf("no auth info returned")
		}
		c.client.SetToken(secret.Auth.ClientToken)
	} else {
		if c.config.Token != "" {
			c.client.SetToken(c.config.Token)
		}
	}

	// Token is already set above in the authentication logic

	secret, err := c.client.Logical().Read(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read secret from Vault at path %s: %w", path, err)
	}

	if secret == nil {
		return nil, fmt.Errorf("secret not found at Vault path: [REDACTED]")
	}

	secretData := &SecretData{
		Path: path,
		Data: make(map[string][]byte),
	}

	// Handle both KV v1 and KV v2 formats
	var dataMap map[string]interface{}
	if secret.Data != nil {
		if dataInterface, ok := secret.Data["data"]; ok {
			dataMap = dataInterface.(map[string]interface{})
		} else {
			dataMap = secret.Data
		}
	}

	for key, value := range dataMap {
		switch v := value.(type) {
		case string:
			secretData.Data[key] = []byte(v)
		case int, int64, float64, bool:
			secretData.Data[key] = []byte(fmt.Sprintf("%v", v))
		default:
			return nil, fmt.Errorf("unsupported value type for key %s: %T", key, v)
		}
	}

	return secretData, nil
}

func (c *Client) GetClient() *api.Client {
	return c.client
}
