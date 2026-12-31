package cognitive

import (
	"net/url"
	"strings"
)

// IsLocalFallbackEligible reports whether a provider may be chosen automatically
// as a fallback or auto-recovery target without crossing an external boundary.
func IsLocalFallbackEligible(providerID string, cfg ProviderConfig) bool {
	if !cfg.Enabled || strings.TrimSpace(cfg.ModelID) == "" {
		return false
	}
	boundary, valid := EffectiveDataBoundary(providerID, cfg)
	if !valid || boundary != DataBoundaryLocalOnly {
		return false
	}
	policy := strings.ToLower(strings.TrimSpace(cfg.UsagePolicy))
	switch policy {
	case "", UsagePolicyLocalFirst, UsagePolicyAllowEscalation:
		return true
	default:
		return false
	}
}

func (r *Router) isLocalFallbackEligible(providerID string) bool {
	if r == nil || r.Config == nil || !r.providerConfiguredForExecution(providerID) {
		return false
	}
	cfg, ok := r.Config.Providers[providerID]
	if !ok {
		return false
	}
	return IsLocalFallbackEligible(providerID, cfg)
}

func (r *Router) isAutoConfigureFallbackEligible(providerID string) bool {
	if r == nil || r.Config == nil {
		return false
	}
	cfg, ok := r.Config.Providers[providerID]
	if !ok {
		return !isNetworkAdapter(r.Adapters[providerID])
	}
	if strings.EqualFold(strings.TrimSpace(cfg.Type), "mock") && !isNetworkAdapter(r.Adapters[providerID]) {
		boundary, valid := EffectiveDataBoundary(providerID, cfg)
		policy := strings.ToLower(strings.TrimSpace(cfg.UsagePolicy))
		return valid && boundary == DataBoundaryLocalOnly && (policy == "" || policy == UsagePolicyLocalFirst || policy == UsagePolicyAllowEscalation)
	}
	return IsLocalFallbackEligible(providerID, cfg)
}

func isPublicNonSensitivePayload(d *OutboundDisclosurePolicy) bool {
	if d == nil {
		return false
	}
	if strings.ToLower(strings.TrimSpace(d.DataClassification)) != ClassificationPublic {
		return false
	}
	return !d.ContainsRecalledMemory &&
		!d.ContainsPrivateContext &&
		!d.ContainsConversationHist &&
		!d.ContainsToolResults &&
		!d.ContainsWorkspaceContext &&
		!d.ContainsArtifacts
}

func roleAllowed(rolesAllowed []string, callerRole string) bool {
	if len(rolesAllowed) == 0 {
		return true
	}
	target := strings.ToLower(strings.TrimSpace(callerRole))
	for _, allowed := range rolesAllowed {
		norm := strings.ToLower(strings.TrimSpace(allowed))
		if norm == "all" || norm == "*" || norm == target {
			return true
		}
	}
	return false
}

func isNetworkAdapter(adapter LLMProvider) bool {
	switch adapter.(type) {
	case *OpenAIAdapter, *OllamaAdapter, *AnthropicAdapter, *GoogleAdapter:
		return true
	default:
		return false
	}
}

func isUnconfiguredInProcessStub(cfg ProviderConfig) bool {
	driver := strings.ToLower(strings.TrimSpace(cfg.Type))
	if driver == "" {
		driver = strings.ToLower(strings.TrimSpace(cfg.Driver))
	}
	if driver == "anthropic" || driver == "google" || driver == "openai" {
		return false
	}
	return strings.TrimSpace(cfg.DataBoundary) == "" &&
		strings.TrimSpace(cfg.Location) == "" &&
		strings.TrimSpace(cfg.Endpoint) == ""
}

func isLocalEndpoint(rawEndpoint string) bool {
	parsed, err := url.Parse(strings.TrimSpace(rawEndpoint))
	if err != nil || parsed.Hostname() == "" {
		return false
	}
	host := strings.ToLower(parsed.Hostname())
	switch host {
	case "localhost", "127.0.0.1", "::1", "0.0.0.0",
		"host.docker.internal", "host.rancher-desktop.internal",
		"ollama", "vllm", "lmstudio":
		return true
	}
	return strings.HasSuffix(host, ".local") ||
		strings.HasSuffix(host, ".svc") ||
		strings.HasSuffix(host, ".cluster.local")
}

func isKnownLocalProviderID(providerID string) bool {
	switch strings.ToLower(strings.TrimSpace(providerID)) {
	case "ollama", "emergency-ollama", "local-ollama-dev", "local-sovereign", "lmstudio", "vllm":
		return true
	default:
		return false
	}
}
