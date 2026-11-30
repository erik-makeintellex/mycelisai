package server

import (
	"context"
	"net/http"
	"strings"
	"time"
)

// ServiceStatus represents the health of one system service.
type ServiceStatus struct {
	Name      string `json:"name"`
	Status    string `json:"status"` // "online" | "offline" | "degraded"
	Detail    string `json:"detail,omitempty"`
	Address   string `json:"address,omitempty"`
	Warning   string `json:"warning,omitempty"`
	LatencyMs int64  `json:"latency_ms,omitempty"`
}

// GET /api/v1/services/status — health snapshot of all system services.
func (s *AdminServer) HandleServicesStatus(w http.ResponseWriter, r *http.Request) {
	var services []ServiceStatus
	addressBook := ResolveServiceAddressBook(s.Cognitive)

	// ── NATS ─────────────────────────────────────────────────────────────
	natsEntry, _ := addressBook.EntryFor("nats")
	natsStatus := ServiceStatus{Name: "nats", Address: natsEntry.Address, Warning: natsEntry.LoopbackWarning}
	if s.Reactive != nil && s.Reactive.Connected() {
		natsStatus.Status = "online"
		natsStatus.Detail = "JetStream connected"
	} else {
		natsStatus.Status = "offline"
		natsStatus.Detail = "No NATS connection — streaming and triggers paused"
	}
	services = append(services, natsStatus)

	// ── PostgreSQL ────────────────────────────────────────────────────────
	pgEntry, _ := addressBook.EntryFor("postgres")
	dbStatus := ServiceStatus{Name: "postgres", Address: pgEntry.Address, Warning: pgEntry.LoopbackWarning}
	workspaceEpoch := ""
	if s.DB != nil {
		start := time.Now()
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		err := s.DB.PingContext(ctx)
		cancel()
		dbStatus.LatencyMs = time.Since(start).Milliseconds()
		if err == nil {
			dbStatus.Status = "online"
			dbStatus.Detail = "PostgreSQL + pgvector reachable"
			workspaceEpoch = s.resolveWorkspaceEpoch(r.Context())
		} else {
			dbStatus.Status = "offline"
			dbStatus.Detail = "Ping failed: " + err.Error()
		}
	} else {
		dbStatus.Status = "offline"
		dbStatus.Detail = "DB handle not initialised"
	}
	services = append(services, dbStatus)

	// ── Cognitive Engine ──────────────────────────────────────────────────
	cogStatus := ServiceStatus{Name: "cognitive"}
	if s.Cognitive == nil || s.Cognitive.Config == nil {
		cogStatus.Status = "offline"
		cogStatus.Detail = "Cognitive router not initialised"
	} else {
		availability := s.Cognitive.ExecutionAvailability("chat", "")
		enabledCount := 0
		totalCount := len(s.Cognitive.Config.Providers)
		for _, p := range s.Cognitive.Config.Providers {
			if p.Enabled {
				enabledCount++
			}
		}
		if !availability.Available {
			cogStatus.Status = "degraded"
			cogStatus.Detail = availability.Summary
		} else if enabledCount == 0 {
			cogStatus.Status = "degraded"
			cogStatus.Detail = "No providers enabled"
		} else {
			cogStatus.Status = "online"
			cogStatus.Detail = itoa(enabledCount) + "/" + itoa(totalCount) + " providers enabled"
		}
	}
	services = append(services, cogStatus)

	// ── Local Ollama (Ollama-first runtime contract) ─────────────────────────
	textEntry, _ := addressBook.EntryFor("text_ai")
	ollamaStatus := ServiceStatus{Name: "ollama", Address: textEntry.Address, Warning: textEntry.LoopbackWarning}
	if s.Cognitive == nil || s.Cognitive.Config == nil {
		ollamaStatus.Status = "offline"
		ollamaStatus.Detail = "Cognitive router not initialised"
	} else if cfg, ok := s.Cognitive.Config.Providers["ollama"]; !ok {
		ollamaStatus.Status = "degraded"
		ollamaStatus.Detail = "Ollama provider not configured"
	} else if !cfg.Enabled {
		ollamaStatus.Status = "degraded"
		ollamaStatus.Detail = "Ollama provider disabled"
	} else if s.Cognitive.Adapters == nil || s.Cognitive.Adapters["ollama"] == nil {
		ollamaStatus.Status = "degraded"
		ollamaStatus.Detail = "Ollama enabled but adapter not initialized"
	} else {
		ollamaStatus.Status = "online"
		detail := "Model " + cfg.ModelID
		if cfg.Endpoint != "" {
			detail += " @ " + cfg.Endpoint
		}
		// Keep details compact to avoid noisy UI status cards.
		ollamaStatus.Detail = strings.TrimSpace(detail)
	}
	services = append(services, ollamaStatus)

	// ── Reactive Engine ───────────────────────────────────────────────────
	reactiveStatus := ServiceStatus{Name: "reactive"}
	if s.Reactive == nil {
		reactiveStatus.Status = "offline"
		reactiveStatus.Detail = "Not initialised"
	} else if !s.Reactive.Connected() {
		reactiveStatus.Status = "degraded"
		reactiveStatus.Detail = "NATS offline — subscriptions paused"
	} else {
		n := s.Reactive.ActiveSubscriptionCount()
		reactiveStatus.Status = "online"
		reactiveStatus.Detail = itoa(n) + " active subscription(s)"
	}
	services = append(services, reactiveStatus)

	// ── Communications Gateway ────────────────────────────────────────────
	commsStatus := ServiceStatus{Name: "comms"}
	if s.Comms == nil {
		commsStatus.Status = "offline"
		commsStatus.Detail = "Communications gateway not initialized"
	} else {
		providers := s.Comms.ListProviders()
		if len(providers) == 0 {
			commsStatus.Status = "degraded"
			commsStatus.Detail = "No communication providers registered"
		} else {
			configured := 0
			for _, p := range providers {
				if p.Configured {
					configured++
				}
			}
			if configured == 0 {
				commsStatus.Status = "degraded"
				commsStatus.Detail = "0/" + itoa(len(providers)) + " providers configured"
			} else {
				commsStatus.Status = "online"
				commsStatus.Detail = itoa(configured) + "/" + itoa(len(providers)) + " providers configured"
			}
		}
	}
	services = append(services, commsStatus)

	// ── Group Collaboration Bus Monitor ──────────────────────────────────
	groupBusStatus := ServiceStatus{Name: "groups_bus"}
	if s.GroupBus == nil {
		groupBusStatus.Status = "offline"
		groupBusStatus.Detail = "Group bus monitor not initialized"
	} else {
		snap := s.GroupBus.Snapshot(s.NC != nil && s.NC.IsConnected())
		switch snap.Status {
		case "online":
			groupBusStatus.Status = "online"
		case "degraded":
			groupBusStatus.Status = "degraded"
		default:
			groupBusStatus.Status = "offline"
		}
		if snap.PublishedCount == 0 {
			groupBusStatus.Detail = "No group broadcasts yet"
		} else if snap.LastGroupID != "" {
			groupBusStatus.Detail = "Last group: " + snap.LastGroupID + " (" + itoa(int(snap.PublishedCount)) + " total)"
		} else {
			groupBusStatus.Detail = itoa(int(snap.PublishedCount)) + " group broadcast(s)"
		}
		if snap.LastError != "" && groupBusStatus.Status != "offline" {
			groupBusStatus.Status = "degraded"
			groupBusStatus.Detail = "Last error: " + snap.LastError
		}
	}
	services = append(services, groupBusStatus)

	payload := map[string]any{"ok": true, "data": services}
	if workspaceEpoch != "" {
		payload["meta"] = map[string]any{"workspace_epoch": workspaceEpoch}
	}
	respondJSON(w, payload)
}

func (s *AdminServer) resolveWorkspaceEpoch(parent context.Context) string {
	if s == nil || s.DB == nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(parent, 1500*time.Millisecond)
	defer cancel()
	var dbOID, createdAt string
	err := s.DB.QueryRowContext(ctx, `
		SELECT d.oid::text,
		       COALESCE((SELECT to_char(created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US"Z"')
		                 FROM users ORDER BY created_at ASC LIMIT 1), '')
		FROM pg_catalog.pg_database d
		WHERE d.datname = current_database()
	`).Scan(&dbOID, &createdAt)
	if err != nil {
		return ""
	}
	dbOID = strings.TrimSpace(dbOID)
	createdAt = strings.TrimSpace(createdAt)
	if dbOID == "" && createdAt == "" {
		return ""
	}
	if createdAt != "" {
		return dbOID + ":" + createdAt
	}
	return dbOID
}

// itoa converts an int to a string without importing strconv at top-level.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	buf := [20]byte{}
	pos := len(buf)
	neg := n < 0
	if neg {
		n = -n
	}
	for n > 0 {
		pos--
		buf[pos] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		pos--
		buf[pos] = '-'
	}
	return string(buf[pos:])
}
