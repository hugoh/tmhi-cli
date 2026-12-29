package internal

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tmhi "github.com/hugoh/tmhi-gateway/v3"
	"github.com/pterm/pterm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
	capturer "github.com/zenizh/go-capturer"
	"go.uber.org/goleak"
)

func TestFetchWithFeedback_Success(t *testing.T) {
	result, err := fetchWithFeedback(
		t.Context(),
		newTestApp(nil).newSpinner,
		"Test operation",
		func(context.Context) (string, error) {
			return "success", nil
		},
		nil,
	)

	require.NoError(t, err)
	assert.Equal(t, "success", result)
}

func TestFetchWithFeedback_Error(t *testing.T) {
	expectedErr := errors.New("operation failed")
	result, err := fetchWithFeedback(
		t.Context(),
		newTestApp(nil).newSpinner,
		"Test operation",
		func(context.Context) (string, error) {
			return "partial", expectedErr
		},
		nil,
	)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "Test operation")
	assert.Contains(t, err.Error(), "operation failed")
	assert.Empty(t, result, "error path must return zero value, not partial result")
}

func TestFetchWithFeedback_WithPointerType(t *testing.T) {
	type testResult struct {
		Value int
	}

	result, err := fetchWithFeedback(
		t.Context(),
		newTestApp(nil).newSpinner,
		"Test operation",
		func(context.Context) (*testResult, error) {
			return &testResult{Value: 42}, nil
		},
		nil,
	)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 42, result.Value)
}

func TestFetchWithFeedback_ErrorWrapping(t *testing.T) {
	originalErr := errors.New("underlying error")
	_, err := fetchWithFeedback(
		t.Context(),
		newTestApp(nil).newSpinner,
		"Doing something",
		func(context.Context) (int, error) {
			return 0, originalErr
		},
		nil,
	)

	require.Error(t, err)
	assert.ErrorIs(t, err, originalErr, "error should wrap the original error")
}

func TestFetchWithFeedback_WithDisplay(t *testing.T) {
	displayCalled := false

	var displayedResult string

	result, err := fetchWithFeedback(
		t.Context(),
		newTestApp(nil).newSpinner,
		"Test operation",
		func(context.Context) (string, error) {
			return "test value", nil
		},
		func(r string) {
			displayCalled = true
			displayedResult = r
		},
	)

	require.NoError(t, err)
	assert.Equal(t, "test value", result)
	assert.True(t, displayCalled, "display function should be called")
	assert.Equal(t, "test value", displayedResult)
}

func TestFetchWithFeedback_SpinnerError(t *testing.T) {
	a := newTestApp(nil)
	a.newSpinner = func(_ string) (spinner, error) {
		return nil, errors.New("spinner failed")
	}

	_, err := fetchWithFeedback(
		t.Context(),
		a.newSpinner,
		"Test operation",
		func(context.Context) (string, error) {
			return "should not reach", nil
		},
		nil,
	)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "spinner failed")
}

func TestPtermConfirm_ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	confirmed, err := ptermConfirm(ctx, "irrelevant", false)
	require.ErrorIs(t, err, context.Canceled)
	assert.False(t, confirmed)

	// The background goroutine keeps blocking on the keyboard listener (see
	// ptermConfirmLeakIgnores); assert nothing beyond that known leak remains.
	assert.NoError(t, goleak.Find(ptermConfirmLeakIgnores()...))
}

func TestDefaultConfigPath(t *testing.T) {
	path := defaultConfigPath()
	require.NotEmpty(t, path)
	require.Contains(t, path, ".tmhi-cli.toml")
}

func TestDefaultConfigPath_HomeError(t *testing.T) {
	t.Setenv("HOME", "")

	path := defaultConfigPath()
	require.Equal(t, ".tmhi-cli.toml", path)
}

func TestBuildFlags(t *testing.T) {
	flags := newApp("").flags()

	require.Len(t, flags, 11)
}

func TestBuildCommands(t *testing.T) {
	commands := newApp("").commands()

	require.Len(t, commands, 6)
	require.Equal(t, "login", commands[0].Name)
	require.Equal(t, "reboot", commands[1].Name)
	require.Equal(t, cmdInfo, commands[2].Name)
	require.Equal(t, "status", commands[3].Name)
	require.Equal(t, "signal", commands[4].Name)
	require.Equal(t, "req", commands[5].Name)
}

func TestCmd_Help(t *testing.T) {
	oldArgs := os.Args
	os.Args = []string{appName, "--help"}

	t.Cleanup(func() { os.Args = oldArgs })

	var err error

	out := capturer.CaptureOutput(func() {
		err = Cmd("test-version")
	})

	require.NoError(t, err)
	assert.Contains(t, out, "Utility to interact with T-Mobile Home Internet gateway")
}

func TestCmd_Version(t *testing.T) {
	oldArgs := os.Args
	os.Args = []string{appName, "--version"}

	t.Cleanup(func() { os.Args = oldArgs })

	testVersion := "test-version-123"

	var err error

	out := capturer.CaptureOutput(func() {
		err = Cmd(testVersion)
	})

	require.NoError(t, err)
	assert.Contains(
		t,
		out,
		testVersion,
		"expected version output to contain %q, got: %q",
		testVersion,
		out,
	)
}

func TestSetupColor_Never(t *testing.T) {
	// Reset pterm state before test
	pterm.EnableStyling()

	cmd := &cli.Command{
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  ConfigColor,
				Value: "never",
			},
		},
	}

	// Simulate parsing the flag
	_ = cmd.Set("color", "never")

	setupColor(cmd)
	assert.True(t, pterm.RawOutput, "pterm.RawOutput should be true after --color=never")
}

func TestSetupColor_Always(t *testing.T) {
	// First disable, then test that "always" keeps colors enabled
	pterm.DisableStyling()
	pterm.EnableStyling()

	cmd := &cli.Command{
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  ConfigColor,
				Value: "always",
			},
		},
	}

	_ = cmd.Set("color", "always")

	setupColor(cmd)
	assert.False(t, pterm.RawOutput, "pterm.RawOutput should be false after --color=always")
}

func TestSetupColor_AutoDefault(t *testing.T) {
	// Test that --color=auto (the default) correctly detects terminal state
	// When stdout is not a terminal (like in tests), styling should be disabled
	pterm.EnableStyling()

	cmd := &cli.Command{
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  ConfigColor,
				Value: "auto",
			},
		},
	}

	// Don't set the flag - test default behavior
	setupColor(cmd)

	// In test environment, stdout is typically not a terminal
	// so styling should be disabled
	assert.True(
		t,
		pterm.RawOutput,
		"pterm.RawOutput should be true in non-terminal environment with --color=auto",
	)
}

func TestApplyLightBgTheme(t *testing.T) {
	applyLightBgTheme()

	assert.Equal(t, pterm.Style{pterm.FgDefault}, pterm.ThemeDefault.SpinnerTextStyle)
}

func TestDebugFlagAction(t *testing.T) {
	pterm.DisableDebugMessages()
	t.Cleanup(pterm.DisableDebugMessages)

	flags := newApp("").flags()

	var debugFlag *cli.BoolFlag

	for _, f := range flags {
		if bf, ok := f.(*cli.BoolFlag); ok && bf.Name == ConfigDebug {
			debugFlag = bf

			break
		}
	}

	require.NotNil(t, debugFlag)
	require.NotNil(t, debugFlag.Action)

	cmd := &cli.Command{Flags: flags}
	err := debugFlag.Action(t.Context(), cmd, true)
	require.NoError(t, err)
	assert.True(t, pterm.PrintDebugMessages, "debug mode should enable debug messages")
}

func TestQuietFlagAction(t *testing.T) {
	pterm.EnableOutput()
	t.Cleanup(pterm.EnableOutput)

	flags := newApp("").flags()

	var quietFlag *cli.BoolFlag

	for _, f := range flags {
		if bf, ok := f.(*cli.BoolFlag); ok && bf.Name == ConfigQuiet {
			quietFlag = bf

			break
		}
	}

	require.NotNil(t, quietFlag)
	require.NotNil(t, quietFlag.Action)

	cmd := &cli.Command{Flags: flags}
	err := quietFlag.Action(t.Context(), cmd, true)
	require.NoError(t, err)
	assert.False(t, pterm.Output, "quiet mode should mute pterm")
}

func TestInitGateway_Success(t *testing.T) {
	cfg := &Config{
		Model:    ARCADYAN,
		IP:       "192.168.12.1",
		Username: "admin",
		Password: "password",
		Timeout:  DefaultTimeout,
		Retries:  1,
	}

	gateway, err := newApp("").initGateway(cfg, true)
	require.NoError(t, err)
	assert.NotNil(t, gateway)
}

func TestInitGateway_ValidationError(t *testing.T) {
	gateway, err := newApp("").initGateway(&Config{}, true)
	require.Error(t, err)
	assert.Nil(t, gateway)
}

func TestInfo_FetchError(t *testing.T) {
	expectedErr := errors.New("info fetch failed")
	a := newTestApp(&mockGateway{infoErr: expectedErr})

	err := a.info(t.Context(), &cli.Command{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "info fetch failed")
}

func TestGatewayInitErrors(t *testing.T) {
	tests := []struct {
		name    string
		handler func(*app) cli.ActionFunc
	}{
		{cmdLogin, func(a *app) cli.ActionFunc { return a.login }},
		{cmdInfo, func(a *app) cli.ActionFunc { return a.info }},
		{cmdStatus, func(a *app) cli.ActionFunc { return a.status }},
		{cmdSignal, func(a *app) cli.ActionFunc { return a.signal }},
		{"reboot", func(a *app) cli.ActionFunc { return a.reboot }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := newTestApp(nil)
			a.initGateway = func(*Config, bool) (tmhi.Gateway, error) {
				return nil, errors.New("gateway init failed")
			}

			err := tt.handler(a)(t.Context(), &cli.Command{})
			require.Error(t, err)
			assert.Contains(t, err.Error(), "gateway init failed")
		})
	}
}

func TestConfirmOnTerminal_RefusesWithoutTerminal(t *testing.T) {
	devNull, err := os.Open(os.DevNull)
	require.NoError(t, err)

	oldStdin := os.Stdin
	os.Stdin = devNull

	t.Cleanup(func() {
		os.Stdin = oldStdin
		_ = devNull.Close()
	})

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	confirmed, err := confirmOnTerminal(ctx, "irrelevant", true)
	require.ErrorIs(t, err, errCannotConfirm)
	assert.False(t, confirmed)
}

func runCmd(t *testing.T, args ...string) (string, string, error) {
	t.Helper()

	oldArgs := os.Args
	oldSpinnerWriter := pterm.DefaultSpinner.Writer

	os.Args = append([]string{appName}, args...)

	t.Cleanup(func() {
		os.Args = oldArgs
		pterm.DefaultSpinner.Writer = oldSpinnerWriter

		pterm.EnableOutput()
	})

	var (
		stdout string
		err    error
	)

	stderr := capturer.CaptureStderr(func() {
		// pterm holds on to the os.Stderr it saw at startup.
		pterm.DefaultSpinner.Writer = os.Stderr
		stdout = capturer.CaptureStdout(func() { err = Cmd("test-version") })
	})

	return stdout, stderr, err
}

func TestCmd_ErrorsGoToStderrOnce(t *testing.T) {
	// The invalid method makes the request fail before anything is sent.
	failingReq := []string{
		"--" + ConfigModel,
		ARCADYAN,
		"--" + ConfigPassword,
		testPassword,
		cmdReq,
		"BAD METHOD",
		"/",
	}

	tests := []struct {
		name string
		args []string
		want string
	}{
		{"usage error", []string{"--invalid-flag"}, "invalid-flag"},
		{"invalid config", []string{cmdLogin}, "--" + ConfigModel + ": cannot be blank"},
		{"failed operation", failingReq, "invalid method"},
	}

	for _, tt := range tests {
		for _, quiet := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/quiet=%t", tt.name, quiet), func(t *testing.T) {
				args := tt.args
				if quiet {
					args = append([]string{"--" + ConfigQuiet}, args...)
				}

				stdout, stderr, err := runCmd(t, args...)
				require.Error(t, err)
				assert.Empty(t, stdout)
				assert.Equal(t, 1, strings.Count(stderr, tt.want), stderr)
			})
		}
	}
}

func writeConfig(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "config.toml")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	return path
}

func TestCmd_BadConfigFileIsReported(t *testing.T) {
	t.Run("malformed", func(t *testing.T) {
		path := writeConfig(t, "[gateway\nmodel = \"ARCADYAN\"\n")

		pterm.EnableStyling()

		_, stderr, err := runCmd(t, "--config", path, cmdStatus)
		require.ErrorIs(t, err, errConfigFile)
		assert.Contains(t, stderr, path)
		assert.NotContains(t, stderr, "\x1b[", "no color codes outside a terminal")
	})

	t.Run("explicit path does not exist", func(t *testing.T) {
		_, _, err := runCmd(t, "--config", filepath.Join(t.TempDir(), "nope.toml"), cmdStatus)
		require.ErrorIs(t, err, errConfigFile)
		require.ErrorIs(t, err, os.ErrNotExist)
	})

	t.Run("default path may be missing", func(t *testing.T) {
		_, _, err := runCmd(t, cmdStatus)
		require.ErrorIs(t, err, ErrInvalidConfig)
	})
}

func parseConfig(t *testing.T, args ...string) *Config {
	t.Helper()

	a := newApp("")
	cmd := &cli.Command{
		Flags:  a.flags(),
		Before: before,
		Action: func(context.Context, *cli.Command) error { return nil },
		Commands: []*cli.Command{
			{Name: cmdStatus, Action: func(context.Context, *cli.Command) error { return nil }},
		},
	}
	require.NoError(t, cmd.Run(t.Context(), append([]string{appName}, args...)))

	return a.config
}

func TestPasswordPrecedence(t *testing.T) {
	path := writeConfig(t, "[login]\npassword = \"from-file\"\n")

	assert.Equal(t, "from-file", parseConfig(t, "-c", path).Password)

	t.Setenv("TMHI_PASSWORD", "from-env")
	assert.Equal(t, "from-env", parseConfig(t, "-c", path).Password)
	assert.Equal(
		t,
		"from-flag",
		parseConfig(t, "-c", path, "--login.password", "from-flag").Password,
	)
}

func TestConfigFileFillsConfig(t *testing.T) {
	path := writeConfig(t, `
retries = 2
timeout = "10s"

[gateway]
model = "NOK5G21"
ip = "10.0.0.1"

[login]
username = "someone"
password = "s3cret"
`)

	assert.Equal(t, &Config{
		Model:    NOK5G21,
		IP:       "10.0.0.1",
		Username: "someone",
		Password: "s3cret",
		Timeout:  10 * time.Second,
		Retries:  2,
	}, parseConfig(t, "-c", path))
}

func TestConfigFlagPosition(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	require.NoError(t, os.WriteFile(
		filepath.Join(home, ".tmhi-cli.toml"),
		[]byte("retries = 9\n[gateway]\nmodel = \"ARCADYAN\"\n"),
		0o600,
	))

	path := writeConfig(t, "[gateway]\nmodel = \"NOK5G21\"\nip = \"10.0.0.1\"\n")

	for name, args := range map[string][]string{
		"before the command": {"-c", path, cmdStatus},
		"after the command":  {cmdStatus, "-c", path},
	} {
		t.Run(name, func(t *testing.T) {
			cfg := parseConfig(t, args...)
			assert.Equal(t, NOK5G21, cfg.Model)
			assert.Equal(t, "10.0.0.1", cfg.IP)
			assert.Zero(t, cfg.Retries, "the default file must not be read")
		})
	}

	t.Run("flags after the command win over the file", func(t *testing.T) {
		cfg := parseConfig(t, cmdStatus, "-c", path, "--"+ConfigIP, "10.0.0.2")
		assert.Equal(t, "10.0.0.2", cfg.IP)
		assert.Equal(t, NOK5G21, cfg.Model)
	})
}

func TestCmd_InvalidConfigValueNamesFileAndKey(t *testing.T) {
	path := writeConfig(t, "timeout = 10\n")

	_, stderr, err := runCmd(t, "--config", path, cmdStatus)
	require.ErrorIs(t, err, errConfigFile)
	assert.Contains(t, stderr, path)
	assert.Contains(t, stderr, ConfigTimeout)
}
