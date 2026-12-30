package contextstate

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zalando/go-keyring"

	"github.com/thalassa-cloud/cli/internal/credentials"
)

func TestLoginWithAPIEndpointClearsBrowserSession(t *testing.T) {
	keyring.MockInit()
	t.Cleanup(credentials.ResetKeyring)
	t.Setenv(credentials.ThalassaCredentialStoreEnvVar, credentials.StoreKeychain)

	path := filepath.Join(t.TempDir(), ".tcloud")
	globalConfigManager = NewConfigFileContextManager(path)
	require.NoError(t, globalConfigManager.AddOrMergeContext(Context{
		Name: "default",
		Users: Users{
			Name: "default",
			User: User{},
		},
		Servers: Servers{Name: "api", API: API{Server: "https://api.example.com"}},
	}))
	require.NoError(t, globalConfigManager.Set("default"))

	ctx, err := globalConfigManager.Get()
	require.NoError(t, err)
	ctx.Users.User.SetBrowserTokens("browser-access", "browser-refresh", time.Now().Add(time.Hour))
	require.NoError(t, CombineConfigContext(ctx))
	require.NoError(t, Save())

	require.NoError(t, LoginWithAPIEndpoint(context.Background(), "stored-pat", "https://api.example.com"))

	got, err := GetContextConfiguration()
	require.NoError(t, err)
	assert.Equal(t, "stored-pat", got.Users.User.Token)
	assert.Empty(t, got.Users.User.AccessToken)
	assert.Empty(t, got.Users.User.RefreshToken())
	assert.Empty(t, got.Users.User.ClientID)
	assert.Empty(t, got.Users.User.ClientSecret)
	assert.Empty(t, got.Users.User.Secrets().AccessTokenExpiry)
	assert.False(t, got.Users.User.AccessTokenExpired(time.Now().Add(24*time.Hour), 0))
}
