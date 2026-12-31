package aetherrf

import (
	"encoding/json"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultHTTPTimeout       = 30 * time.Second
	defaultEventPollInterval = 10 * time.Second
	defaultGrantTTLSeconds   = 900
	defaultGrantMaxJobs      = 2
	defaultDiscussionTimeout = 10 * time.Minute
	defaultDiscussionPollGap = 2 * time.Second
	defaultWaitSeconds       = 20
)

// Config holds owner-supplied AetherRF station connection parameters.
// AETHERRF_URL and AETHERRF_SECRET are optional: when absent, the connector
// stays cleanly disabled and Mycelis operates normally without a station.
type Config struct {
	BaseURL           string
	Secret            string `json:"-"`
	DefaultProfiles   []string
	HTTPTimeout       time.Duration
	EventPollInterval time.Duration
	DefaultGrantTTL   int
	DefaultMaxJobs    int
	DiscussionTimeout time.Duration
	DiscussionPollGap time.Duration
}

// ConfigFromEnv builds Config strictly from environment variables.
func ConfigFromEnv() Config {
	cfg := Config{
		BaseURL:           strings.TrimRight(strings.TrimSpace(os.Getenv("AETHERRF_URL")), "/"),
		Secret:            strings.TrimSpace(os.Getenv("AETHERRF_SECRET")),
		DefaultProfiles:   parseCSVEnv(os.Getenv("AETHERRF_DEFAULT_PROFILES")),
		HTTPTimeout:       defaultHTTPTimeout,
		EventPollInterval: defaultEventPollInterval,
		DefaultGrantTTL:   defaultGrantTTLSeconds,
		DefaultMaxJobs:    defaultGrantMaxJobs,
		DiscussionTimeout: defaultDiscussionTimeout,
		DiscussionPollGap: defaultDiscussionPollGap,
	}
	if raw := strings.TrimSpace(os.Getenv("AETHERRF_EVENT_POLL_SECONDS")); raw != "" {
		if secs, err := strconv.Atoi(raw); err == nil && secs > 0 {
			cfg.EventPollInterval = time.Duration(secs) * time.Second
		}
	}
	return cfg
}

// Enabled reports whether both station URL and broker secret are configured.
func (c Config) Enabled() bool {
	return strings.TrimSpace(c.BaseURL) != "" && strings.TrimSpace(c.Secret) != ""
}

// StationKey returns a stable non-secret identifier for persisting cursors.
func (c Config) StationKey() string {
	trimmed := strings.TrimRight(strings.TrimSpace(c.BaseURL), "/")
	if trimmed == "" {
		return "unconfigured"
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Host == "" {
		return trimmed
	}
	return strings.ToLower(parsed.Scheme + "://" + parsed.Host + parsed.Path)
}

// Normalized returns a copy with safe defaults applied.
func (c Config) Normalized() Config {
	out := c
	out.BaseURL = strings.TrimRight(strings.TrimSpace(out.BaseURL), "/")
	out.Secret = strings.TrimSpace(out.Secret)
	if out.HTTPTimeout <= 0 {
		out.HTTPTimeout = defaultHTTPTimeout
	}
	if out.EventPollInterval <= 0 {
		out.EventPollInterval = defaultEventPollInterval
	}
	if out.DefaultGrantTTL <= 0 {
		out.DefaultGrantTTL = defaultGrantTTLSeconds
	}
	if out.DefaultMaxJobs < 0 {
		out.DefaultMaxJobs = defaultGrantMaxJobs
	}
	if out.DiscussionTimeout <= 0 {
		out.DiscussionTimeout = defaultDiscussionTimeout
	}
	if out.DiscussionPollGap <= 0 {
		out.DiscussionPollGap = defaultDiscussionPollGap
	}
	return out
}

// String redacts Secret so Config can never accidentally leak into logs.
func (c Config) String() string {
	redacted := "[unset]"
	if c.Secret != "" {
		redacted = "[redacted]"
	}
	return "aetherrf.Config{BaseURL:" + c.BaseURL + ",Secret:" + redacted + "}"
}

// MarshalJSON ensures Secret is never serialized even if embedded or logged.
func (c Config) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		BaseURL           string   `json:"base_url"`
		Configured        bool     `json:"configured"`
		DefaultProfiles   []string `json:"default_profiles,omitempty"`
		DefaultGrantTTL   int      `json:"default_grant_ttl"`
		DefaultMaxJobs    int      `json:"default_max_jobs"`
		EventPollSeconds  int      `json:"event_poll_seconds"`
	}{
		BaseURL:          c.BaseURL,
		Configured:       c.Enabled(),
		DefaultProfiles:  c.DefaultProfiles,
		DefaultGrantTTL:  c.DefaultGrantTTL,
		DefaultMaxJobs:   c.DefaultMaxJobs,
		EventPollSeconds: int(c.EventPollInterval / time.Second),
	})
}

func parseCSVEnv(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
