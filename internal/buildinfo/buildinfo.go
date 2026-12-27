package buildinfo

import (
	"strings"
	"sync"
)

const defaultVersion = "0.1.0-dev"

var (
	mu      sync.RWMutex
	version = defaultVersion
)

// SetVersion updates the active build version used in outbound User-Agent headers.
// A leading "v" prefix is stripped and blank values fall back to the default version.
func SetVersion(v string) {
	cleaned := strings.TrimSpace(v)
	cleaned = strings.TrimPrefix(cleaned, "v")
	if cleaned == "" {
		cleaned = defaultVersion
	}

	mu.Lock()
	version = cleaned
	mu.Unlock()
}

// Version returns the active normalized build version.
func Version() string {
	mu.RLock()
	v := version
	mu.RUnlock()
	return v
}

// CLIUserAgent returns the outbound HTTP User-Agent for apinot provider checks.
func CLIUserAgent() string {
	return "apinot-CLI/" + Version()
}

// AlertUserAgent returns the outbound HTTP User-Agent for apinot webhook alerts.
func AlertUserAgent() string {
	return "apinot-AlertEngine/" + Version()
}
