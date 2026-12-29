package internal

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testPassword = "password"

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr error
	}{
		{
			name: "valid config with ARCADYAN",
			config: Config{
				Model:    ARCADYAN,
				IP:       defaultIP,
				Username: defaultUser,
				Password: testPassword,
				Timeout:  5 * time.Second,
				Retries:  0,
			},
			wantErr: nil,
		},
		{
			name: "valid config with NOK5G21",
			config: Config{
				Model:    "NOK5G21",
				IP:       defaultIP,
				Username: defaultUser,
				Password: testPassword,
				Timeout:  5 * time.Second,
			},
			wantErr: nil,
		},
		{
			name: "IP as hostname",
			config: Config{
				Model:    ARCADYAN,
				IP:       "gateway.local",
				Username: defaultUser,
				Password: testPassword,
				Timeout:  5 * time.Second,
			},
			wantErr: nil,
		},
		{
			name: "missing model",
			config: Config{
				IP:       defaultIP,
				Username: defaultUser,
				Password: testPassword,
				Timeout:  5 * time.Second,
			},
			wantErr: ErrInvalidConfig,
		},
		{
			name: "invalid model",
			config: Config{
				Model:    "INVALID",
				IP:       defaultIP,
				Username: defaultUser,
				Password: testPassword,
				Timeout:  5 * time.Second,
			},
			wantErr: ErrInvalidConfig,
		},
		{
			name: "missing IP",
			config: Config{
				Model:    ARCADYAN,
				Username: defaultUser,
				Password: testPassword,
				Timeout:  5 * time.Second,
			},
			wantErr: ErrInvalidConfig,
		},
		{
			name: "invalid IP format",
			config: Config{
				Model:    ARCADYAN,
				IP:       "invalid ip with spaces",
				Username: defaultUser,
				Password: testPassword,
				Timeout:  5 * time.Second,
			},
			wantErr: ErrInvalidConfig,
		},
		{
			name: "valid hostname with hyphen",
			config: Config{
				Model:    ARCADYAN,
				IP:       "invalid-ip",
				Username: defaultUser,
				Password: testPassword,
				Timeout:  5 * time.Second,
			},
			wantErr: nil,
		},
		{
			name: "missing username",
			config: Config{
				Model:    ARCADYAN,
				IP:       defaultIP,
				Password: testPassword,
				Timeout:  5 * time.Second,
			},
			wantErr: ErrInvalidConfig,
		},
		{
			name: "invalid timeout",
			config: Config{
				Model:    ARCADYAN,
				IP:       defaultIP,
				Username: defaultUser,
				Password: testPassword,
				Timeout:  0,
			},
			wantErr: ErrInvalidConfig,
		},
		{
			name: "negative retries",
			config: Config{
				Model:    ARCADYAN,
				IP:       defaultIP,
				Username: defaultUser,
				Password: testPassword,
				Timeout:  5 * time.Second,
				Retries:  -1,
			},
			wantErr: ErrInvalidConfig,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate(true)
			if tt.wantErr != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestFlagNameFromField_KnownField(t *testing.T) {
	result := flagNameFromField("Model")
	assert.Equal(t, ConfigModel, result)
}

func TestFlagNameFromField_UnknownField(t *testing.T) {
	result := flagNameFromField("UnknownField")
	assert.Equal(t, "unknownfield", result)
}

func TestConfig_Validate_ListsFlagsInStableOrder(t *testing.T) {
	err := (&Config{}).Validate(true)
	require.ErrorIs(t, err, ErrInvalidConfig)
	assert.Regexp(t, `--gateway\.ip: .*; --gateway\.model: .*; --login\.password: `, err.Error())
}

func TestConfig_Validate_CredentialsOnlyNeededForLogin(t *testing.T) {
	cfg := &Config{Model: ARCADYAN, IP: defaultIP, Timeout: DefaultTimeout}

	require.NoError(t, cfg.Validate(false))
	require.ErrorIs(t, cfg.Validate(true), ErrInvalidConfig)
}
