package service

import (
	"ksyun.com/cbd/klog-sdk/credentials"
	"net"
	"net/http"
	"time"
)

// DefaultChainCredentials is a Credentials which will find the first available
// credentials Value from the list of Providers.
//
// This should be used in the default case. Once the type of credentials are
// known switching to the specific Credentials will be more efficient.
var DefaultChainCredentials = credentials.NewChainCredentials(
	[]credentials.Provider{
		&credentials.EnvProvider{},
		&credentials.SharedCredentialsProvider{Filename: "", Profile: ""},
	})

const (
	CompressMethodNone = "none"
	CompressMethodLz4  = "lz4"
)

type Config struct {
	Credentials             *credentials.Credentials
	Endpoint                string
	DisableSSL              bool
	HTTPClient              *http.Client
	Logger                  Logger
	LogLevel                int
	MaxRetries              int
	DisableComputeChecksums bool
	CompressMethod          string
}

func MakeConfig(config *Config) *Config {
	if config.Credentials == nil {
		config.Credentials = DefaultChainCredentials
	}

	if config.LogLevel == 0 {
		config.LogLevel = LevelInfo
	}

	if config.Logger == nil {
		config.Logger = newKLogger(config.LogLevel, nil)
	}

	if config.MaxRetries == 0 {
		config.MaxRetries = 3
	}

	if config.CompressMethod == "" {
		config.CompressMethod = CompressMethodLz4
	}

	if config.HTTPClient == nil {
		config.HTTPClient = &http.Client{
			Transport: &http.Transport{
				Proxy: http.ProxyFromEnvironment,
				DialContext: (&net.Dialer{
					Timeout:   10 * time.Second,
					KeepAlive: 30 * time.Second,
				}).DialContext,
				MaxIdleConns:          100,
				IdleConnTimeout:       30 * time.Second,
				TLSHandshakeTimeout:   10 * time.Second,
				ExpectContinueTimeout: 1 * time.Second,
			},
			Timeout: 10 * time.Second,
		}
	}

	return config
}
