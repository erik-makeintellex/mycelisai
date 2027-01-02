package a2a

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// CardConfig specifies operator-controlled metadata for building the A2A Agent Card.
type CardConfig struct {
	Name        string
	Description string
	BaseURL     string
	Version     string
	OrgName     string
}

type teamYAMLStub struct {
	ID          string `yaml:"id"`
	Name        string `yaml:"name"`
	Type        string `yaml:"type"`
	Description string `yaml:"description"`
	Members     []struct {
		Role string `yaml:"role"`
	} `yaml:"members"`
}

// LoadStandingTeamSkills parses standing team YAML manifests under teamsDir
// into safe public A2A Skill descriptors. System prompts, internal NATS topics,
// credentials, and private host configurations are intentionally excluded.
func LoadStandingTeamSkills(teamsDir string) ([]Skill, error) {
	trimmed := strings.TrimSpace(teamsDir)
	if trimmed == "" {
		return nil, nil
	}
	entries, err := os.ReadDir(trimmed)
	if err != nil {
		return nil, fmt.Errorf("a2a: read teams dir %q: %w", trimmed, err)
	}
	skills := make([]Skill, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := strings.ToLower(entry.Name())
		if !strings.HasSuffix(name, ".yaml") && !strings.HasSuffix(name, ".yml") {
			continue
		}
		raw, readErr := os.ReadFile(filepath.Join(trimmed, entry.Name()))
		if readErr != nil {
			continue
		}
		var doc teamYAMLStub
		if unmarshalErr := yaml.Unmarshal(raw, &doc); unmarshalErr != nil {
			continue
		}
		id := strings.TrimSpace(doc.ID)
		if id == "" {
			id = strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
		}
		displayName := strings.TrimSpace(doc.Name)
		if displayName == "" {
			displayName = id
		}
		desc := strings.TrimSpace(doc.Description)
		if desc == "" {
			desc = fmt.Sprintf("Governed Mycelis standing team (%s).", displayName)
		}
		tags := []string{"mycelis", "standing-team"}
		if t := strings.TrimSpace(doc.Type); t != "" {
			tags = append(tags, t)
		}
		roleSeen := map[string]struct{}{}
		for _, m := range doc.Members {
			role := strings.TrimSpace(m.Role)
			if role != "" {
				if _, exists := roleSeen[role]; !exists {
					roleSeen[role] = struct{}{}
					tags = append(tags, role)
				}
			}
		}
		skills = append(skills, Skill{
			ID:          id,
			Name:        displayName,
			Description: desc,
			Tags:        tags,
			InputModes:  []string{"text/plain", "application/json"},
			OutputModes: []string{"text/plain", "application/json"},
		})
	}
	sort.Slice(skills, func(i, j int) bool { return skills[i].ID < skills[j].ID })
	return skills, nil
}

// BuildAgentCard constructs an A2A v1.0 AgentCard declaring JSONRPC and
// HTTP+JSON bindings, bearer authentication requirements, and governed skills.
func BuildAgentCard(cfg CardConfig, teamSkills []Skill, orgSkills []Skill) *AgentCard {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}
	name := strings.TrimSpace(cfg.Name)
	if name == "" {
		name = "Mycelis Soma"
	}
	desc := strings.TrimSpace(cfg.Description)
	if desc == "" {
		desc = "Sovereign agentic operating environment exposing governed Soma orchestration and standing team capabilities over A2A v1.0."
	}
	version := strings.TrimSpace(cfg.Version)
	if version == "" {
		version = "1.2.7"
	}
	org := strings.TrimSpace(cfg.OrgName)
	if org == "" {
		org = "Mycelis"
	}

	merged := make([]Skill, 0, len(teamSkills)+len(orgSkills))
	seen := make(map[string]struct{}, len(teamSkills)+len(orgSkills))
	for _, list := range [][]Skill{teamSkills, orgSkills} {
		for _, sk := range list {
			id := strings.TrimSpace(sk.ID)
			if id == "" {
				continue
			}
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			merged = append(merged, sk)
		}
	}

	return &AgentCard{
		ProtocolVersion: SupportedVersion,
		Name:            name,
		Description:     desc,
		URL:             baseURL + "/api/v1/a2a",
		Version:         version,
		Provider:        &ProviderInfo{Organization: org},
		Capabilities: Capabilities{
			Streaming:              true,
			PushNotifications:      false,
			StateTransitionHistory: true,
		},
		DefaultInputModes:  []string{"text/plain", "application/json"},
		DefaultOutputModes: []string{"text/plain", "application/json"},
		SupportedInterfaces: []InterfaceDecl{
			{
				ProtocolBinding: "JSONRPC",
				URL:             baseURL + "/api/v1/a2a/rpc",
				ProtocolVersion: SupportedVersion,
			},
			{
				ProtocolBinding: "HTTP+JSON",
				URL:             baseURL + "/api/v1/a2a",
				ProtocolVersion: SupportedVersion,
			},
		},
		SecuritySchemes: map[string]SecurityScheme{
			"bearerAuth": {
				Type:         "http",
				Scheme:       "bearer",
				BearerFormat: "JWT or Mycelis API Key",
				Description:  "Authenticated caller identity enforcing tenant, project, channel, and RBAC boundaries.",
			},
		},
		Security: []map[string][]string{{"bearerAuth": {}}},
		Skills:   merged,
	}
}

func canonicalCardPayload(card *AgentCard) ([]byte, error) {
	clone := *card
	clone.Signatures = nil
	return json.Marshal(clone)
}

// SignAgentCardJWS appends a compact HS256 detached JWS signature over the
// canonical JSON representation of card (excluding signatures).
func SignAgentCardJWS(card *AgentCard, signingKey []byte, keyID string) error {
	if card == nil || len(signingKey) == 0 {
		return nil
	}
	payload, err := canonicalCardPayload(card)
	if err != nil {
		return err
	}
	header := map[string]string{"alg": "HS256", "typ": "JOSE"}
	if strings.TrimSpace(keyID) != "" {
		header["kid"] = strings.TrimSpace(keyID)
	}
	headerJSON, err := json.Marshal(header)
	if err != nil {
		return err
	}
	enc := base64.RawURLEncoding
	protectedB64 := enc.EncodeToString(headerJSON)
	payloadB64 := enc.EncodeToString(payload)
	signingInput := protectedB64 + "." + payloadB64

	mac := hmac.New(sha256.New, signingKey)
	_, _ = mac.Write([]byte(signingInput))
	sigB64 := enc.EncodeToString(mac.Sum(nil))

	card.Signatures = append(card.Signatures, CardSignature{
		Protected: protectedB64,
		Signature: sigB64,
	})
	return nil
}

// VerifyAgentCardJWS validates at least one signature on card against signingKey.
func VerifyAgentCardJWS(card *AgentCard, signingKey []byte) error {
	if card == nil || len(card.Signatures) == 0 || len(signingKey) == 0 {
		return ErrSignatureInvalid
	}
	payload, err := canonicalCardPayload(card)
	if err != nil {
		return err
	}
	enc := base64.RawURLEncoding
	payloadB64 := enc.EncodeToString(payload)
	for _, sig := range card.Signatures {
		signingInput := sig.Protected + "." + payloadB64
		mac := hmac.New(sha256.New, signingKey)
		_, _ = mac.Write([]byte(signingInput))
		expected := enc.EncodeToString(mac.Sum(nil))
		if hmac.Equal([]byte(sig.Signature), []byte(expected)) {
			return nil
		}
	}
	return ErrSignatureInvalid
}
