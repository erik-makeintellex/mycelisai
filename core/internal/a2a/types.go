// Package a2a implements the Wave 4 Agent-to-Agent (A2A v1.0) edge protocol
// gateway for Mycelis. Internal orchestration remains on NATS JetStream + CTS;
// this package projects governed Mycelis teams, mission runs, and event streams
// onto A2A v1.0 Agent Cards, Tasks, Parts, JSON-RPC, and HTTP+JSON SSE streams.
package a2a

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	VersionHeader    = "A2A-Version"
	SupportedVersion = "1.0"
)

var (
	// ErrUnsupportedVersion is returned when the A2A-Version header is missing or not 1.0.
	ErrUnsupportedVersion = errors.New("A2A-Version: 1.0 header is required")
	// ErrInvalidPayload is returned when an A2A message or JSON-RPC body is malformed.
	ErrInvalidPayload = errors.New("invalid A2A request payload")
	// ErrUnknownMethod is returned for unsupported JSON-RPC method names.
	ErrUnknownMethod = errors.New("unsupported A2A JSON-RPC method")
	// ErrSignatureInvalid is returned when a JWS Agent Card signature fails verification.
	ErrSignatureInvalid = errors.New("invalid A2A Agent Card JWS signature")
)

// ValidateVersionHeader enforces the A2A-Version: 1.0 contract fail-closed.
func ValidateVersionHeader(raw string) error {
	if strings.TrimSpace(raw) != SupportedVersion {
		return fmt.Errorf("%w (got %q)", ErrUnsupportedVersion, strings.TrimSpace(raw))
	}
	return nil
}

// AgentCard is the A2A v1.0 discovery document served at /.well-known/agent-card.json.
type AgentCard struct {
	ProtocolVersion     string                    `json:"protocolVersion"`
	Name                string                    `json:"name"`
	Description         string                    `json:"description"`
	URL                 string                    `json:"url"`
	Version             string                    `json:"version"`
	Provider            *ProviderInfo             `json:"provider,omitempty"`
	Capabilities        Capabilities              `json:"capabilities"`
	DefaultInputModes   []string                  `json:"defaultInputModes"`
	DefaultOutputModes  []string                  `json:"defaultOutputModes"`
	SupportedInterfaces []InterfaceDecl           `json:"supportedInterfaces"`
	SecuritySchemes     map[string]SecurityScheme `json:"securitySchemes,omitempty"`
	Security            []map[string][]string     `json:"security,omitempty"`
	Skills              []Skill                   `json:"skills"`
	Signatures          []CardSignature           `json:"signatures,omitempty"`
}

// ProviderInfo identifies the sovereign Mycelis operator deployment.
type ProviderInfo struct {
	Organization string `json:"organization"`
	URL          string `json:"url,omitempty"`
}

// Capabilities declares supported A2A protocol features.
type Capabilities struct {
	Streaming              bool `json:"streaming"`
	PushNotifications      bool `json:"pushNotifications"`
	StateTransitionHistory bool `json:"stateTransitionHistory"`
}

// InterfaceDecl declares a supported A2A v1.0 transport binding.
type InterfaceDecl struct {
	ProtocolBinding string `json:"protocolBinding"` // JSONRPC | HTTP+JSON
	URL             string `json:"url"`
	ProtocolVersion string `json:"protocolVersion"`
}

// SecurityScheme describes authentication required on A2A task endpoints.
type SecurityScheme struct {
	Type         string `json:"type"`
	Scheme       string `json:"scheme,omitempty"`
	BearerFormat string `json:"bearerFormat,omitempty"`
	Description  string `json:"description,omitempty"`
}

// Skill describes an advertised standing team or organization capability.
type Skill struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Tags        []string `json:"tags,omitempty"`
	InputModes  []string `json:"inputModes,omitempty"`
	OutputModes []string `json:"outputModes,omitempty"`
}

// CardSignature holds an optional JWS signature over the Agent Card payload.
type CardSignature struct {
	Protected string `json:"protected"`
	Signature string `json:"signature"`
}

// Part is the unified A2A v1.0 content carrier (text, structured data, or file).
type Part struct {
	Kind     string         `json:"kind"` // text | data | file
	Text     string         `json:"text,omitempty"`
	Data     map[string]any `json:"data,omitempty"`
	MimeType string         `json:"mimeType,omitempty"`
	URI      string         `json:"uri,omitempty"`
}

// Message carries an A2A v1.0 user or agent turn.
type Message struct {
	MessageID string         `json:"messageId,omitempty"`
	Role      string         `json:"role"` // user | agent
	Parts     []Part         `json:"parts"`
	ContextID string         `json:"contextId,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}

// TextContent concatenates text parts of an A2A Message.
func (m Message) TextContent() string {
	var parts []string
	for _, p := range m.Parts {
		if (p.Kind == "" || p.Kind == "text") && strings.TrimSpace(p.Text) != "" {
			parts = append(parts, strings.TrimSpace(p.Text))
		}
	}
	return strings.Join(parts, "\n")
}

// TaskStatus carries a canonical A2A v1.0 task lifecycle state.
type TaskStatus struct {
	State     string    `json:"state"` // SUBMITTED|WORKING|INPUT_REQUIRED|AUTH_REQUIRED|COMPLETED|FAILED|CANCELED|REJECTED
	Timestamp time.Time `json:"timestamp"`
	Message   *Message  `json:"message,omitempty"`
}

// Artifact is a structured A2A v1.0 deliverable attached to a Task.
type Artifact struct {
	ArtifactID string         `json:"artifactId"`
	Name       string         `json:"name,omitempty"`
	Parts      []Part         `json:"parts"`
	Metadata   map[string]any `json:"metadata,omitempty"`
}

// Task projects a Mycelis mission_run onto the canonical A2A v1.0 Task shape.
type Task struct {
	ID        string         `json:"id"`
	ContextID string         `json:"contextId,omitempty"`
	TenantID  string         `json:"tenantId,omitempty"`
	ProjectID string         `json:"projectId,omitempty"`
	Status    TaskStatus     `json:"status"`
	Artifacts []Artifact     `json:"artifacts,omitempty"`
	History   []Message      `json:"history,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}

// StatusUpdateEvent is emitted over SSE during SendStreamingMessage / SubscribeToTask.
type StatusUpdateEvent struct {
	Kind      string     `json:"kind"` // statusUpdate
	TaskID    string     `json:"taskId"`
	ContextID string     `json:"contextId,omitempty"`
	EventID   string     `json:"eventId,omitempty"`
	Status    TaskStatus `json:"status"`
	Final     bool       `json:"final"`
}

// ArtifactUpdateEvent is emitted over SSE for incremental output / artifacts.
type ArtifactUpdateEvent struct {
	Kind      string   `json:"kind"` // artifactUpdate
	TaskID    string   `json:"taskId"`
	ContextID string   `json:"contextId,omitempty"`
	EventID   string   `json:"eventId,omitempty"`
	Artifact  Artifact `json:"artifact"`
	Append    bool     `json:"append"`
	LastChunk bool     `json:"lastChunk"`
}

// SendMessageRequest is the payload for SendMessage / SendStreamingMessage.
type SendMessageRequest struct {
	Message   Message        `json:"message"`
	ProjectID string         `json:"projectId,omitempty"`
	SessionID string         `json:"sessionId,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}

// JSONRPCRequest models an A2A v1.0 JSON-RPC 2.0 call.
type JSONRPCRequest struct {
	JSONRPC string         `json:"jsonrpc"`
	ID      any            `json:"id"`
	Method  string         `json:"method"`
	Params  map[string]any `json:"params,omitempty"`
}

// JSONRPCError models a JSON-RPC 2.0 error object.
type JSONRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// JSONRPCResponse models an A2A v1.0 JSON-RPC 2.0 response envelope.
type JSONRPCResponse struct {
	JSONRPC string        `json:"jsonrpc"`
	ID      any           `json:"id"`
	Result  any           `json:"result,omitempty"`
	Error   *JSONRPCError `json:"error,omitempty"`
}
