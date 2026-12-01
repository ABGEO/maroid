package depresolver

import (
	"fmt"
	"sync"

	"github.com/abgeo/maroid/apps/hub/internal/apikey"
	"github.com/abgeo/maroid/apps/hub/internal/handler"
)

// APIKeyService initializes and returns the service of the API keys.
func (c *Container) APIKeyService() (*apikey.Service, error) {
	c.apiKeyService.mu.Lock()
	defer c.apiKeyService.mu.Unlock()

	var err error

	c.apiKeyService.once.Do(func() {
		dbInstance, dbErr := c.Database()
		if dbErr != nil {
			err = dbErr

			return
		}

		c.apiKeyService.instance = apikey.NewService(c.Logger(), dbInstance)
	})

	if err != nil {
		c.apiKeyService.once = sync.Once{}

		return nil, fmt.Errorf("initializing api key service: %w", err)
	}

	return c.apiKeyService.instance, nil
}

// buildAPIKeyHandler resolves every dependency of the handler of /auth/api-keys.
func (c *Container) buildAPIKeyHandler() (*handler.APIKey, error) {
	verifier, err := c.TokenVerifier()
	if err != nil {
		return nil, err
	}

	identityResolver, err := c.IdentityResolver()
	if err != nil {
		return nil, err
	}

	service, err := c.APIKeyService()
	if err != nil {
		return nil, err
	}

	return handler.NewAPIKey(c.Logger(), verifier, identityResolver, service), nil
}
