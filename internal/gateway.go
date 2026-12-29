package internal

import (
	"errors"
	"fmt"
	"time"

	tmhi "github.com/hugoh/tmhi-gateway/v3"
)

const retryWait = time.Second

var errUnknownGateway = errors.New("unknown gateway")

//nolint:ireturn
func getGateway(cfg *Config, userAgent string) (tmhi.Gateway, error) {
	gwConfig := &tmhi.GatewayConfig{
		Host:      cfg.IP,
		Username:  cfg.Username,
		Password:  cfg.Password,
		Timeout:   cfg.Timeout,
		Retries:   cfg.Retries,
		RetryWait: retryWait,
		UserAgent: userAgent,
		DryRun:    cfg.DryRun,
		Debug:     cfg.Debug,
	}

	switch cfg.Model {
	case ARCADYAN:
		return tmhi.NewArcadyanGateway(gwConfig), nil
	case NOK5G21:
		return tmhi.NewNokiaGateway(gwConfig), nil
	default:
		return nil, fmt.Errorf("%w: %q", errUnknownGateway, cfg.Model)
	}
}
