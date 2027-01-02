package telemetry

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"sync"
	"time"

	"github.com/mycelis/core/pkg/protocol"
)

const defaultRingCapacity = 256

// Projector subscribes asynchronously to MissionEventEnvelope records and
// projects them onto OpenTelemetry GenAI semantic convention spans with
// Soma -> Council/Team parent-child nesting and strict default redaction.
type Projector struct {
	exporter SpanExporter
	mu       sync.RWMutex
	ring     []GenAISpan
	capacity int
}

// NewProjector builds a GenAI span projector backed by an optional exporter.
func NewProjector(exporter SpanExporter, ringCapacity int) *Projector {
	if ringCapacity <= 0 {
		ringCapacity = defaultRingCapacity
	}
	return &Projector{
		exporter: exporter,
		ring:     make([]GenAISpan, 0, ringCapacity),
		capacity: ringCapacity,
	}
}

// ProjectEvent deterministically transforms a MissionEventEnvelope into an
// OpenTelemetry GenAI span without leaking sensitive payload content.
func (p *Projector) ProjectEvent(ev protocol.MissionEventEnvelope) GenAISpan {
	traceID := deterministicHex("trace:"+ev.RunID, 16)
	somaRootSpanID := deterministicHex("soma-root:"+ev.RunID, 8)
	spanID := deterministicHex("event:"+ev.RunID+":"+ev.ID, 8)

	operation, name, kind, parentSpanID := classifyEventSpan(ev, somaRootSpanID)
	ts := ev.EmittedAt.UTC()
	if ts.IsZero() {
		ts = time.Now().UTC()
	}

	attrs := SanitizePayloadAttributes(ev.Payload)
	attrs[AttrGenAIOperationName] = operation
	attrs[AttrMycelisEventID] = ev.ID
	attrs[AttrMycelisRunID] = ev.RunID
	tenant := strings.TrimSpace(ev.TenantID)
	if tenant == "" {
		tenant = "default"
	}
	attrs[AttrMycelisTenantID] = tenant
	attrs[AttrMycelisEventType] = string(ev.EventType)
	if strings.TrimSpace(ev.SourceAgent) != "" {
		attrs[AttrGenAIAgentName] = strings.TrimSpace(ev.SourceAgent)
	}
	if strings.TrimSpace(ev.SourceTeam) != "" {
		attrs[AttrMycelisSourceTeam] = strings.TrimSpace(ev.SourceTeam)
	}

	statusCode := "OK"
	if ev.Severity == protocol.SeverityError ||
		ev.EventType == protocol.EventToolFailed ||
		ev.EventType == protocol.EventMissionFailed {
		statusCode = "ERROR"
	}

	// Pin Soma's root span ID on mission.started so child delegations always nest cleanly.
	if ev.EventType == protocol.EventMissionStarted || isSomaAgent(ev.SourceAgent) && ev.EventType == protocol.EventAgentStarted {
		spanID = somaRootSpanID
		parentSpanID = ""
	}

	return GenAISpan{
		TraceID:      traceID,
		SpanID:       spanID,
		ParentSpanID: parentSpanID,
		Name:         name,
		Kind:         kind,
		StartTime:    ts,
		EndTime:      ts,
		StatusCode:   statusCode,
		Attributes:   attrs,
	}
}

// HandleEvent projects ev, stores it in the bounded tenant-filterable ring,
// and forwards it to the configured SpanExporter (best-effort, non-fatal).
func (p *Projector) HandleEvent(ev protocol.MissionEventEnvelope) {
	if p == nil || strings.TrimSpace(ev.RunID) == "" {
		return
	}
	span := p.ProjectEvent(ev)

	p.mu.Lock()
	if len(p.ring) >= p.capacity {
		p.ring = append(p.ring[1:], span)
	} else {
		p.ring = append(p.ring, span)
	}
	p.mu.Unlock()

	if p.exporter != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = p.exporter.Export(ctx, span)
	}
}

// RecentSpans returns recently projected spans strictly filtered to tenantID
// (and optional runID), newest first.
func (p *Projector) RecentSpans(tenantID, runID string, limit int) []GenAISpan {
	if p == nil {
		return nil
	}
	if limit <= 0 || limit > p.capacity {
		limit = 50
	}
	wantTenant := strings.TrimSpace(tenantID)
	if wantTenant == "" {
		wantTenant = "default"
	}
	wantRun := strings.TrimSpace(runID)

	p.mu.RLock()
	defer p.mu.RUnlock()

	out := make([]GenAISpan, 0, limit)
	for i := len(p.ring) - 1; i >= 0 && len(out) < limit; i-- {
		sp := p.ring[i]
		spTenant, _ := sp.Attributes[AttrMycelisTenantID].(string)
		if spTenant != wantTenant {
			continue
		}
		if wantRun != "" {
			spRun, _ := sp.Attributes[AttrMycelisRunID].(string)
			if spRun != wantRun {
				continue
			}
		}
		out = append(out, sp)
	}
	return out
}

func classifyEventSpan(ev protocol.MissionEventEnvelope, somaRootSpanID string) (operation, name, kind, parentSpanID string) {
	agent := strings.TrimSpace(ev.SourceAgent)
	switch ev.EventType {
	case protocol.EventToolInvoked, protocol.EventToolCompleted, protocol.EventToolFailed:
		tool := firstString(ev.Payload, "tool", "tool_name", "gen_ai.tool.name")
		if tool == "" {
			tool = "tool"
		}
		return "execute_tool", "execute_tool " + tool, "CLIENT", parentForAgent(ev.RunID, agent, somaRootSpanID)
	case protocol.EventStepRecorded:
		if firstString(ev.Payload, "model", "model_used", "provider", "provider_id") != "" ||
			strings.EqualFold(firstString(ev.Payload, "kind"), "llm") {
			model := firstString(ev.Payload, "model", "model_used")
			if model == "" {
				model = "chat"
			}
			return "chat", "chat " + model, "CLIENT", parentForAgent(ev.RunID, agent, somaRootSpanID)
		}
		return "invoke_agent", "invoke_agent " + fallbackAgent(agent), "INTERNAL", somaRootSpanID
	case protocol.EventTeamSpawned, protocol.EventAgentStarted, protocol.EventAgentStopped:
		target := fallbackAgent(agent)
		if isSomaAgent(agent) {
			return "invoke_agent", "invoke_agent soma", "SERVER", ""
		}
		// Nest Council / Team delegations cleanly beneath Soma's root invoke_agent span.
		return "invoke_agent", "invoke_agent " + target, "INTERNAL", somaRootSpanID
	default:
		if ev.EventType == protocol.EventMissionStarted {
			return "invoke_agent", "invoke_agent soma", "SERVER", ""
		}
		return "invoke_agent", "invoke_agent " + fallbackAgent(agent), "INTERNAL", somaRootSpanID
	}
}

func parentForAgent(runID, agent, somaRootSpanID string) string {
	if agent == "" || isSomaAgent(agent) {
		return somaRootSpanID
	}
	return deterministicHex("agent:"+runID+":"+agent, 8)
}

func isSomaAgent(agent string) bool {
	norm := strings.ToLower(strings.TrimSpace(agent))
	return norm == "" || norm == "soma" || norm == "admin"
}

func fallbackAgent(agent string) string {
	if strings.TrimSpace(agent) == "" {
		return "soma"
	}
	return strings.TrimSpace(agent)
}

func deterministicHex(seed string, numBytes int) string {
	sum := sha256.Sum256([]byte(seed))
	return hex.EncodeToString(sum[:numBytes])
}
