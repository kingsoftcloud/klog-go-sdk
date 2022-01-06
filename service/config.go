package service

import (
	"gitee.com/klogsdk/klog-go-sdk/credentials"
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
	AccessKey               string
	SecretKey               string
	Credentials             *credentials.Credentials
	Endpoint                string
	AppName                 string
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
		if config.AccessKey != "" && config.SecretKey != "" {
			config.Credentials = credentials.NewStaticCredentials(config.AccessKey, config.SecretKey, "")
		} else {
			config.Credentials = DefaultChainCredentials
		}
	}

	if config.LogLevel == 0 {
		config.LogLevel = LevelInfo
	}

	if config.Logger == nil {
		config.Logger = GetStdLogger(config.LogLevel)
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
