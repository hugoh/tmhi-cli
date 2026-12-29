package internal

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
	"github.com/urfave/cli/v3"
)

// ErrInvalidConfig is returned when configuration validation fails.
var ErrInvalidConfig = errors.New("invalid configuration")

var errConfigFile = errors.New("cannot load the configuration file")

// Config holds all configuration values for the CLI application.
type Config struct {
	Model    string
	IP       string
	Username string
	Password string
	Timeout  time.Duration
	Retries  int
	Debug    bool
	DryRun   bool
}

//nolint:gochecknoglobals
var fieldToFlag = map[string]string{
	"Model":    ConfigModel,
	"IP":       ConfigIP,
	"Username": ConfigUsername,
	"Password": ConfigPassword,
	"Timeout":  ConfigTimeout,
	"Retries":  ConfigRetries,
	"Debug":    ConfigDebug,
	"DryRun":   ConfigDryRun,
}

// Validate validates the Config struct and returns formatted errors.
// Credentials are only required when needsLogin is set.
func (c *Config) Validate(needsLogin bool) error {
	err := validation.ValidateStruct(c,
		validation.Field(&c.Model, validation.Required, validation.In(ARCADYAN, NOK5G21)),
		validation.Field(&c.IP, validation.Required, is.Host),
		validation.Field(&c.Username, validation.Required.When(needsLogin)),
		validation.Field(&c.Password, validation.Required.When(needsLogin)),
		validation.Field(&c.Timeout, validation.Required, validation.Min(1*time.Second)),
		validation.Field(&c.Retries, validation.Min(0)),
	)
	if err != nil {
		if errs, ok := errors.AsType[validation.Errors](err); ok {
			return fmt.Errorf("%w: %s", ErrInvalidConfig, describeFieldErrors(errs))
		}

		return fmt.Errorf("%w: %w", ErrInvalidConfig, err)
	}

	return nil
}

// loadConfigFile sets the flags that were given neither on the command line nor
// in the environment from the configuration file.
func loadConfigFile(cmd *cli.Command) error {
	path := cmd.String(ConfigConfig)

	var content map[string]any
	if _, err := toml.DecodeFile(path, &content); err != nil {
		if !cmd.IsSet(ConfigConfig) && errors.Is(err, os.ErrNotExist) {
			return nil
		}

		return fmt.Errorf("%w %q: %w", errConfigFile, path, err)
	}

	for _, name := range []string{
		ConfigModel, ConfigIP, ConfigUsername, ConfigPassword, ConfigRetries, ConfigTimeout,
	} {
		value, found := lookupConfigValue(content, name)
		if !found || cmd.IsSet(name) {
			continue
		}

		if err := cmd.Set(name, fmt.Sprint(value)); err != nil {
			return fmt.Errorf("%w %q: %s: %w", errConfigFile, path, name, err)
		}
	}

	return nil
}

// lookupConfigValue finds a "key" or "table.key" value.
func lookupConfigValue(content map[string]any, name string) (any, bool) {
	if table, key, nested := strings.Cut(name, "."); nested {
		content, _ = content[table].(map[string]any)
		name = key
	}

	value, found := content[name]

	return value, found
}

func describeFieldErrors(errs validation.Errors) string {
	descriptions := make([]string, 0, len(errs))
	for field, fieldErr := range errs {
		descriptions = append(
			descriptions,
			fmt.Sprintf("--%s: %v", flagNameFromField(field), fieldErr),
		)
	}

	slices.Sort(descriptions)

	return strings.Join(descriptions, "; ")
}

func flagNameFromField(field string) string {
	if name, ok := fieldToFlag[field]; ok {
		return name
	}

	return strings.ToLower(field)
}
