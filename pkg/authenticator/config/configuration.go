package config

import (
	"time"
)

// Configuration defines interface for Configuration of an authentication flow
type Configuration interface {
	LoadConfig(settings map[string]string)
	GetEnvVariables() []string
	GetRequiredVariables() []string
	GetDefaultValues() map[string]string
	GetContainerMode() string
	GetTokenFilePath() string
	GetHTTPTimeout() time.Duration
	GetTokenTimeout() time.Duration
	// GetTokenAtomicWrite reports whether the access token file is replaced
	// atomically (temp file + rename) instead of being rewritten in place.
	GetTokenAtomicWrite() bool
}
