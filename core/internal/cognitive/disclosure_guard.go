package cognitive

import (
	"errors"
	"fmt"
	"strings"
)

const (
	DataBoundaryLocalOnly = "local_only"
	DataBoundaryLeavesOrg = "leaves_org"

	UsagePolicyLocalFirst      = "local_first"
	UsagePolicyAllowEscalation = "allow_escalation"
	UsagePolicyRequireApproval = "require_approval"
	UsagePolicyDisallowed      = "disallowed"

	ClassificationPublic     = "public"
	ClassificationInternal   = "internal"
	ClassificationPrivate    = "private"
	ClassificationRestricted = "restricted"

	ExecutionDisclosureBlocked = "disclosure_boundary_blocked"
)

// DisclosureBlockedError is returned when trusted runtime policy blocks an
// outbound inference or embedding request from crossing an unauthorized boundary.
type DisclosureBlockedError struct {
	ProviderID        string
	Boundary          string
	UsagePolicy       string
	Reason            string
	Summary           string
	RecommendedAction string
}

func (e *DisclosureBlockedError) Error() string {
	if e == nil {
		return ""
	}
	if e.Summary != "" {
		return e.Summary
	}
	return fmt.Sprintf("outbound inference blocked for provider %q (%s)", e.ProviderID, e.Reason)
}

// IsDisclosureBlocked unwraps err to a DisclosureBlockedError when present.
func IsDisclosureBlocked(err error) (*DisclosureBlockedError, bool) {
	var blocked *DisclosureBlockedError
	if errors.As(err, &blocked) {
		return blocked, true
	}
	return nil, false
}

// EffectiveDataBoundary resolves the provider's data boundary fail-closed.
// Returns (boundary, true) for recognized boundaries or (raw, false) when unrecognized.
func EffectiveDataBoundary(providerID string, cfg ProviderConfig) (string, bool) {
	raw := strings.ToLower(strings.TrimSpace(cfg.DataBoundary))
	if raw != "" {
		if raw == DataBoundaryLocalOnly || raw == DataBoundaryLeavesOrg {
			return raw, true
		}
		return raw, false
	}

	if strings.EqualFold(strings.TrimSpace(cfg.Location), "remote") {
		return DataBoundaryLeavesOrg, true
	}

	driver := strings.ToLower(strings.TrimSpace(cfg.Type))
	if driver == "" {
		driver = strings.ToLower(strings.TrimSpace(cfg.Driver))
	}
	switch driver {
	case "anthropic", "google", "openai":
		return DataBoundaryLeavesOrg, true
	}

	if endpoint := strings.TrimSpace(cfg.Endpoint); endpoint != "" {
		if isLocalEndpoint(endpoint) {
			return DataBoundaryLocalOnly, true
		}
		return DataBoundaryLeavesOrg, true
	}

	if strings.EqualFold(strings.TrimSpace(cfg.Location), "local") || driver == "ollama" || driver == "mock" || isKnownLocalProviderID(providerID) {
		return DataBoundaryLocalOnly, true
	}

	return DataBoundaryLeavesOrg, true
}

// EvaluateOutboundDisclosure enforces DataBoundary, UsagePolicy, RolesAllowed,
// and outbound payload classification fail-closed at the cognitive router boundary.
func EvaluateOutboundDisclosure(providerID string, cfg ProviderConfig, req InferRequest) error {
	boundary, boundaryValid := EffectiveDataBoundary(providerID, cfg)
	if !boundaryValid {
		return &DisclosureBlockedError{
			ProviderID:        providerID,
			Boundary:          boundary,
			UsagePolicy:       strings.TrimSpace(cfg.UsagePolicy),
			Reason:            "unrecognized_data_boundary",
			Summary:           fmt.Sprintf("Inference blocked: provider %q has unrecognized data_boundary %q.", providerID, boundary),
			RecommendedAction: "Set data_boundary to local_only or leaves_org in Settings -> AI Engines before using this provider.",
		}
	}

	policy := strings.ToLower(strings.TrimSpace(cfg.UsagePolicy))
	if policy == UsagePolicyDisallowed {
		return &DisclosureBlockedError{
			ProviderID:        providerID,
			Boundary:          boundary,
			UsagePolicy:       policy,
			Reason:            "usage_policy_disallowed",
			Summary:           fmt.Sprintf("Inference blocked: provider %q is disallowed by usage policy.", providerID),
			RecommendedAction: "Select an enabled local provider or update the provider policy in Settings -> AI Engines.",
		}
	}

	if req.Disclosure != nil && strings.TrimSpace(req.Disclosure.CallerRole) != "" && !roleAllowed(cfg.RolesAllowed, req.Disclosure.CallerRole) {
		return &DisclosureBlockedError{
			ProviderID:        providerID,
			Boundary:          boundary,
			UsagePolicy:       policy,
			Reason:            "role_not_allowed",
			Summary:           fmt.Sprintf("Inference blocked: role %q is not permitted to use provider %q.", req.Disclosure.CallerRole, providerID),
			RecommendedAction: "Route this role to an authorized local provider or update roles_allowed for the provider.",
		}
	}

	authorizedExternal := req.Disclosure != nil && req.Disclosure.AuthorizedExternal

	if boundary == DataBoundaryLocalOnly {
		return evaluateLocalPolicy(providerID, boundary, policy, authorizedExternal)
	}
	return evaluateExternalPolicy(providerID, boundary, policy, req.Disclosure, authorizedExternal)
}

func evaluateLocalPolicy(providerID, boundary, policy string, authorized bool) error {
	switch policy {
	case "", UsagePolicyLocalFirst, UsagePolicyAllowEscalation:
		return nil
	case UsagePolicyRequireApproval:
		if authorized {
			return nil
		}
		return &DisclosureBlockedError{
			ProviderID:        providerID,
			Boundary:          boundary,
			UsagePolicy:       policy,
			Reason:            "approval_required",
			Summary:           fmt.Sprintf("Inference blocked: provider %q requires explicit approval before use.", providerID),
			RecommendedAction: "Approve this request explicitly or route it to a local_first engine.",
		}
	default:
		return &DisclosureBlockedError{
			ProviderID:        providerID,
			Boundary:          boundary,
			UsagePolicy:       policy,
			Reason:            "unrecognized_usage_policy",
			Summary:           fmt.Sprintf("Inference blocked: provider %q has unrecognized usage_policy %q.", providerID, policy),
			RecommendedAction: "Set usage_policy to local_first, allow_escalation, require_approval, or disallowed.",
		}
	}
}

func evaluateExternalPolicy(providerID, boundary, policy string, disclosure *OutboundDisclosurePolicy, authorized bool) error {
	switch policy {
	case UsagePolicyRequireApproval, UsagePolicyLocalFirst:
		if !authorized {
			return &DisclosureBlockedError{
				ProviderID:        providerID,
				Boundary:          boundary,
				UsagePolicy:       policy,
				Reason:            "external_disclosure_not_authorized",
				Summary:           fmt.Sprintf("External inference blocked: provider %q crosses the leaves_org boundary without explicit authorization.", providerID),
				RecommendedAction: "Start or select a local_only AI Engine (such as Ollama), or explicitly authorize external disclosure for non-restricted requests.",
			}
		}
	case UsagePolicyAllowEscalation:
		if !authorized && !isPublicNonSensitivePayload(disclosure) {
			return &DisclosureBlockedError{
				ProviderID:        providerID,
				Boundary:          boundary,
				UsagePolicy:       policy,
				Reason:            "sensitive_or_unclassified_payload",
				Summary:           fmt.Sprintf("External inference blocked: private, restricted, or unclassified context cannot be sent to leaves_org provider %q.", providerID),
				RecommendedAction: "Use a local_only AI Engine to preserve private memory, conversation history, tool outputs, and workspace artifacts.",
			}
		}
	default:
		return &DisclosureBlockedError{
			ProviderID:        providerID,
			Boundary:          boundary,
			UsagePolicy:       policy,
			Reason:            "missing_or_unrecognized_external_policy",
			Summary:           fmt.Sprintf("External inference blocked: provider %q has missing or unrecognized usage_policy %q for a leaves_org boundary.", providerID, policy),
			RecommendedAction: "Configure a local_only AI Engine or set an explicit usage_policy on the provider.",
		}
	}
	return nil
}

func (r *Router) evaluateOutboundDisclosure(providerID string, req InferRequest) error {
	if r == nil || r.Config == nil {
		return nil
	}
	adapter := r.Adapters[providerID]
	if cfg, ok := r.Config.Providers[providerID]; ok {
		if !isNetworkAdapter(adapter) && isUnconfiguredInProcessStub(cfg) {
			cfg.DataBoundary = DataBoundaryLocalOnly
		}
		return EvaluateOutboundDisclosure(providerID, cfg, req)
	}
	if isNetworkAdapter(adapter) {
		return &DisclosureBlockedError{
			ProviderID:        providerID,
			Boundary:          DataBoundaryLeavesOrg,
			Reason:            "unclassified_network_provider",
			Summary:           fmt.Sprintf("Inference blocked: network provider %q has no registered boundary or disclosure policy.", providerID),
			RecommendedAction: "Register the provider with explicit data_boundary and usage_policy before sending requests.",
		}
	}
	return nil
}
