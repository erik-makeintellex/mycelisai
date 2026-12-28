package cognitive

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"gopkg.in/yaml.v3"
)

// Router manages model selection and inference via Adapters.
// Phase 5.2: Tracks cumulative token usage for telemetry reporting.
type Router struct {
	Config     *BrainConfig
	ConfigPath string // path to cognitive.yaml for persistence
	Adapters   map[string]LLMProvider

	// mu guards concurrent reads/writes to Config.Providers and Adapters
	// during hot-reload operations (AddProvider, UpdateProvider, RemoveProvider).
	mu sync.RWMutex

	// Token telemetry — sliding window for rate calculation
	totalTokens  atomic.Int64 // cumulative tokens processed
	windowStart  atomic.Int64 // unix nanoseconds of window start
	windowTokens atomic.Int64 // tokens in current window
}

// RecordTokens adds to the cumulative and windowed token counters.
func (r *Router) RecordTokens(n int) {
	r.totalTokens.Add(int64(n))
	r.windowTokens.Add(int64(n))
}

// TokenRate returns estimated tokens/second over the current window.
// Resets the window every 60 seconds for fresh measurements.
func (r *Router) TokenRate() float64 {
	now := time.Now().UnixNano()
	start := r.windowStart.Load()

	if start == 0 {
		r.windowStart.Store(now)
		return 0
	}

	elapsed := float64(now-start) / float64(time.Second)
	if elapsed <= 0 {
		return 0
	}

	tokens := float64(r.windowTokens.Load())
	rate := tokens / elapsed

	if elapsed > 60 {
		r.windowTokens.Store(0)
		r.windowStart.Store(now)
	}

	return rate
}

// NewRouter loads configuration and initializes adapters.
func NewRouter(configPath string, db *sql.DB) (*Router, error) {
	var config BrainConfig

	data, err := os.ReadFile(configPath)
	if err == nil {
		if err := yaml.Unmarshal(data, &config); err != nil {
			log.Printf("WARN: Failed to parse brain config: %v", err)
		}
	} else {
		log.Printf("INFO: No local brain config found at %s. Relying on DB/Defaults.", configPath)
		config.Providers = make(map[string]ProviderConfig)
		config.Profiles = make(map[string]string)
	}

	if db != nil {
		if err := loadFromDB(db, &config); err != nil {
			log.Printf("ERROR: Failed to load Cognitive Registry from DB: %v", err)
		} else {
			log.Println("✅ Cognitive Registry Loaded from DB.")
		}
	}

	applyEnvOverrides(&config)
	for id, provider := range config.Providers {
		config.Providers[id] = NormalizeProviderTokenDefaults(provider)
	}

	r := &Router{
		Config:     &config,
		ConfigPath: configPath,
		Adapters:   make(map[string]LLMProvider),
	}

	for id, pConfig := range config.Providers {
		log.Printf("DEBUG: Initializing provider %s with endpoint %s", id, pConfig.Endpoint)
		adapter, initErr := initProviderAdapter(pConfig)
		if initErr != nil {
			fmt.Printf("⚠️ Failed to init provider %s: %v\n", id, initErr)
			continue
		}
		r.Adapters[id] = adapter
	}

	if len(r.Adapters) == 0 {
		log.Println("WARN: Zero cognitive adapters initialized after YAML/DB/env resolution. Cognitive Engine will operate in DEGRADED mode until an explicit provider endpoint is configured.")
	}

	if rebound := r.EnsureDefaultProfileBindings(); len(rebound) > 0 {
		log.Printf("INFO: rebound default cognitive profiles to fallback provider: %v", rebound)
	}

	if len(r.Adapters) > 0 {
		r.AutoConfigureStartup(context.Background())
	}

	return r, nil
}

func initProviderAdapter(pConfig ProviderConfig) (LLMProvider, error) {
	inputType := pConfig.Type
	if inputType == "" {
		inputType = pConfig.Driver
	}
	switch inputType {
	case "openai", "openai_compatible":
		return NewOpenAIAdapter(pConfig)
	case "anthropic":
		return NewAnthropicAdapter(pConfig)
	case "google":
		return NewGoogleAdapter(pConfig)
	case "ollama":
		pConfig.Type = "openai_compatible"
		return NewOpenAIAdapter(pConfig)
	default:
		return nil, fmt.Errorf("unknown provider type: %s", inputType)
	}
}
