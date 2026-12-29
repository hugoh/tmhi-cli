package internal

import (
	"context"
	"fmt"

	"github.com/pterm/pterm"
	clival "github.com/urfave/cli-validation"
	"github.com/urfave/cli/v3"
)

// Configuration flag names.
const (
	ConfigAutoConfirm string = "yes"
	ConfigColor       string = "color"
	ConfigConfig      string = "config"
	ConfigDebug       string = "debug"
	ConfigDryRun      string = "dry-run"
	ConfigGateway     string = "gateway."
	ConfigIP          string = ConfigGateway + "ip"
	ConfigLogin       string = "login."
	ConfigModel       string = ConfigGateway + "model"
	ConfigPassword    string = ConfigLogin + "password"
	ConfigQuiet       string = "quiet"
	ConfigRetries     string = "retries"
	ConfigTimeout     string = "timeout"
	ConfigUsername    string = ConfigLogin + "username"
)

const envPassword = "TMHI_PASSWORD"

func (a *app) commands() []*cli.Command {
	return []*cli.Command{
		{
			Name:   cmdLogin,
			Usage:  "Verify that the credentials can log the tool in",
			Action: a.login,
		},
		{
			Name:  "reboot",
			Usage: "Reboot the router",
			Flags: []cli.Flag{
				&cli.BoolFlag{
					Name:    ConfigAutoConfirm,
					Aliases: []string{"y"},
					Value:   false,
					Usage:   "skip confirmation prompts",
				},
			},
			Action: a.reboot,
		},
		{
			Name:   cmdInfo,
			Usage:  "Get gateway information",
			Action: a.info,
		},
		{
			Name:   cmdStatus,
			Usage:  "Check gateway status",
			Action: a.status,
		},
		{
			Name:   cmdSignal,
			Usage:  "Display signal strength information",
			Action: a.signal,
		},
		{
			Name:      cmdReq,
			Usage:     "Make a custom HTTP request to the gateway",
			ArgsUsage: "<HTTP method> <path>",
			Flags: []cli.Flag{
				&cli.BoolFlag{
					Name:    cmdLogin,
					Aliases: []string{"l"},
					Value:   false,
					Usage:   "login before making request",
				},
			},
			Action: a.req,
		},
	}
}

func (a *app) flags() []cli.Flag { //nolint:funlen
	return []cli.Flag{
		&cli.StringFlag{
			Name:      ConfigConfig,
			Aliases:   []string{"c"},
			Usage:     "use the specified TOML configuration file",
			Value:     defaultConfigPath(),
			TakesFile: true,
		},
		&cli.BoolFlag{
			Name:        ConfigDebug,
			Aliases:     []string{"d"},
			Value:       false,
			Usage:       "display debugging output in the console",
			Destination: &a.config.Debug,
			Action: func(_ context.Context, _ *cli.Command, v bool) error {
				if v {
					pterm.EnableDebugMessages()
				}

				return nil
			},
		},
		&cli.StringFlag{
			Name:      ConfigColor,
			Value:     autoValue,
			Usage:     "colorize output: always, never, auto",
			Validator: clival.Enum("always", "never", autoValue),
		},
		&cli.BoolFlag{
			Name:    ConfigQuiet,
			Aliases: []string{"q"},
			Value:   false,
			Usage:   "quiet mode, only shows errors",
			Action: func(_ context.Context, _ *cli.Command, v bool) error {
				if v {
					pterm.DisableOutput()
				}

				return nil
			},
		},
		&cli.BoolFlag{
			Name:        ConfigDryRun,
			Aliases:     []string{"D"},
			Value:       false,
			Usage:       "do not perform any change to the gateway",
			Destination: &a.config.DryRun,
		},
		&cli.StringFlag{
			Name:        ConfigModel,
			Usage:       fmt.Sprintf("gateway model: options: %s, %s", ARCADYAN, NOK5G21),
			Destination: &a.config.Model,
		},
		&cli.StringFlag{
			Name:        ConfigIP,
			Value:       defaultIP,
			Usage:       "gateway IP",
			Destination: &a.config.IP,
		},
		&cli.StringFlag{
			Name:        ConfigUsername,
			Value:       defaultUser,
			Usage:       "admin username",
			Destination: &a.config.Username,
		},
		&cli.StringFlag{
			Name:        ConfigPassword,
			Sources:     cli.EnvVars(envPassword),
			Required:    false,
			Usage:       "admin password",
			Destination: &a.config.Password,
		},
		&cli.IntFlag{
			Name:        ConfigRetries,
			Value:       0,
			Usage:       "number of retries",
			Destination: &a.config.Retries,
		},
		&cli.DurationFlag{
			Name:        ConfigTimeout,
			Value:       DefaultTimeout,
			Usage:       "request timeout (e.g. 5s, 1m)",
			Destination: &a.config.Timeout,
		},
	}
}
