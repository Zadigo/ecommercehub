package tests

import (
	"context"
	"paymentrouter/internal/utils"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoadSettings(t *testing.T) {
	ctx := t.Context()
	ctx = context.WithValue(ctx, "rootDir", "..")
	t.Run("should load settings file", func(t *testing.T) {
		settings, err := utils.LoadSettings("..", nil)

		assert.NoError(t, err)
		assert.NotNil(t, settings)
		assert.True(t, settings.Debug)
		assert.Len(t, settings.Providers, 1)

		t.Run("should be able to get provider", func(t *testing.T) {
			provider := utils.GetProvider(utils.PROVIDER_STRIPE, settings)
			assert.NotNil(t, provider)
			assert.Equal(t, utils.PROVIDER_STRIPE, provider.Name)
		})
	})
}
