package aetherrf

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"time"
)

type simStation struct {
	mu                 sync.Mutex
	server             *httptest.Server
	brokerSecret       string
	mode               string
	mcpEnabled         bool
	modelConnected     bool
	emergencyStop      bool
	rejectWaitSeconds  bool
	offline            bool
	injectNextJob503   bool
	holdQueuedJobs     bool
	seenOriginHeader   bool
	jobPostAttempts    int
	grants             map[string]*MintedGrant
	tokenToGrant       map[string]*MintedGrant
	grantIdem          map[string]string
	jobs               map[string]*Job
	jobIdem            map[string]string
	jobIdemHash        map[string]string
	discussions        map[string]*Discussion
	events             []Event
	expiredBeforeIndex int
}

func newSimStation(brokerSecret string) *simStation {
	s := &simStation{
		brokerSecret:   brokerSecret,
		mode:           ModeSimulation,
		mcpEnabled:     true,
		modelConnected: true,
		grants:         make(map[string]*MintedGrant),
		tokenToGrant:   make(map[string]*MintedGrant),
		grantIdem:      make(map[string]string),
		jobs:           make(map[string]*Job),
		jobIdem:        make(map[string]string),
		jobIdemHash:    make(map[string]string),
		discussions:    make(map[string]*Discussion),
		events: []Event{
			{Cursor: "cur_1", Type: "station.started", OccurredAt: time.Now().UTC().Add(-2 * time.Minute), Data: map[string]any{"mode": ModeSimulation}},
			{Cursor: "cur_2", Type: "observation.recorded", OccurredAt: time.Now().UTC().Add(-1 * time.Minute), ObservationID: "obs_sim_001", Data: map[string]any{"mode": ModeSimulation}},
		},
	}
	s.server = httptest.NewServer(http.HandlerFunc(s.handle))
	return s
}

func (s *simStation) Close()      { s.server.Close() }
func (s *simStation) URL() string { return s.server.URL }

func (s *simStation) writeProblem(w http.ResponseWriter, status int, code, reason, title string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(Problem{
		Type: "https://aetherrf.local/problems/" + code, Title: title, Status: status, Code: code, Reason: reason,
	})
}

func (s *simStation) authToken(r *http.Request) string {
	return strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
}

func (s *simStation) handle(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.offline {
		s.writeProblem(w, http.StatusServiceUnavailable, "shutting_down", "", "station offline")
		return
	}
	if r.URL.Path == "/mcp" {
		s.handleMCP(w, r)
		return
	}
	tok := s.authToken(r)
	isBroker := tok == s.brokerSecret
	grant := s.tokenToGrant[tok]
	isActiveGrant := grant != nil && grant.State == "active" && time.Now().UTC().Before(grant.ExpiresAt)
	if !isBroker && !isActiveGrant {
		s.writeProblem(w, http.StatusUnauthorized, "unauthenticated", "", "invalid or revoked credential")
		return
	}

	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/v1/me":
		s.handleMe(w, isBroker, grant)
	case r.Method == http.MethodGet && r.URL.Path == "/v1/station":
		s.handleStation(w)
	case r.Method == http.MethodPost && r.URL.Path == "/v1/grants":
		s.handleMintGrant(w, r, isBroker)
	case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/v1/grants/") && strings.HasSuffix(r.URL.Path, "/revoke"):
		s.handleRevokeGrant(w, r, isBroker)
	case r.Method == http.MethodPost && r.URL.Path == "/v1/jobs":
		s.handleSubmitJob(w, r, grant)
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/v1/jobs/"):
		id := strings.TrimPrefix(r.URL.Path, "/v1/jobs/")
		if job, ok := s.jobs[id]; ok {
			_ = json.NewEncoder(w).Encode(job)
			return
		}
		s.writeProblem(w, http.StatusNotFound, "not_found", "", "job not found")
	case r.Method == http.MethodGet && r.URL.Path == "/v1/events":
		s.handleEvents(w, r)
	case r.Method == http.MethodPost && r.URL.Path == "/v1/discussions":
		s.handleStartDiscussion(w, r, isBroker)
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/v1/discussions/"):
		s.handleGetDiscussion(w, r)
	default:
		s.writeProblem(w, http.StatusNotFound, "not_found", "", "unknown route")
	}
}

func (s *simStation) handleMe(w http.ResponseWriter, isBroker bool, grant *MintedGrant) {
	if isBroker {
		me := Me{
			Kind: "broker", ClientID: "cli_mycelis", Name: "mycelis",
			Scopes: []string{"observe", "submit", "cancel", "discuss"}, Profiles: []string{"fm_baseline"},
		}
		if s.modelConnected {
			me.Discuss = &DiscussInfo{Connections: []DiscussConnection{{Name: "local-ollama", Model: "qwen2.5:7b"}}}
		}
		_ = json.NewEncoder(w).Encode(me)
		return
	}
	_ = json.NewEncoder(w).Encode(Me{
		Kind: "agent", ClientID: "cli_mycelis", Scopes: grant.Scopes, Profiles: grant.Profiles,
		GrantID: grant.ID, AgentID: grant.AgentID, TeamID: grant.TeamID, RunID: grant.RunID,
		Grant: &GrantQuota{ExpiresAt: grant.ExpiresAt, MaxJobs: grant.MaxJobs, JobsUsed: grant.JobsUsed},
	})
}

func (s *simStation) handleStation(w http.ResponseWriter) {
	now := time.Now().UTC()
	st := Station{
		StationID: "sim-station-1", Mode: s.mode, Version: "0.1.0-sim", Now: now,
		Session:  StationSession{ID: "ses_1", StartedAt: now.Add(-time.Hour), LastHeartbeatAt: now},
		Receiver: StationReceiver{State: "ok"},
		Journal:  StationJournal{State: "ok", SizeBytes: 4096},
	}
	if s.emergencyStop {
		st.Hold = &StationHold{Since: now}
	}
	_ = json.NewEncoder(w).Encode(st)
}

func (s *simStation) handleMintGrant(w http.ResponseWriter, r *http.Request, isBroker bool) {
	if !isBroker {
		s.writeProblem(w, http.StatusForbidden, "forbidden", "", "broker only")
		return
	}
	key := r.Header.Get("Idempotency-Key")
	var req GrantRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	if existingID, ok := s.grantIdem[key]; ok {
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(s.grants[existingID].Grant)
		return
	}
	id := fmt.Sprintf("grt_%d", len(s.grants)+1)
	tok := fmt.Sprintf("rfg_secret_token_%d", len(s.grants)+1)
	mg := &MintedGrant{
		Grant: Grant{
			ID: id, ClientID: "cli_mycelis", AgentID: req.AgentID, TeamID: req.TeamID, RunID: req.RunID,
			Scopes: req.Scopes, Profiles: req.Profiles, MaxJobs: req.MaxJobs, JobsUsed: 0,
			State: "active", ExpiresAt: time.Now().UTC().Add(time.Duration(req.TTLSeconds) * time.Second),
		},
		Token: tok,
	}
	s.grants[id] = mg
	s.tokenToGrant[tok] = mg
	s.grantIdem[key] = id
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(mg)
}

func (s *simStation) handleRevokeGrant(w http.ResponseWriter, r *http.Request, isBroker bool) {
	if !isBroker {
		s.writeProblem(w, http.StatusForbidden, "forbidden", "", "broker only")
		return
	}
	id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/v1/grants/"), "/revoke")
	mg, ok := s.grants[id]
	if !ok {
		s.writeProblem(w, http.StatusNotFound, "not_found", "", "grant not found")
		return
	}
	mg.State = "revoked"
	for _, job := range s.jobs {
		if job.GrantID == id && !job.IsTerminal() {
			job.State = "cancelled"
		}
	}
	_ = json.NewEncoder(w).Encode(mg.Grant)
}

func (s *simStation) handleSubmitJob(w http.ResponseWriter, r *http.Request, grant *MintedGrant) {
	s.jobPostAttempts++
	if grant == nil {
		s.writeProblem(w, http.StatusForbidden, "forbidden", "", "broker cannot scan directly")
		return
	}
	if s.injectNextJob503 {
		s.injectNextJob503 = false
		s.writeProblem(w, http.StatusServiceUnavailable, "shutting_down", "", "restarting")
		return
	}
	if s.emergencyStop {
		s.writeProblem(w, http.StatusUnprocessableEntity, "declined", "emergency_stop", "receiver held by owner")
		return
	}
	key := r.Header.Get("Idempotency-Key")
	var req JobRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	bodyBytes, _ := json.Marshal(req)
	reqHash := HashRequest("submit_job", bodyBytes)
	if existingID, ok := s.jobIdem[key]; ok {
		if s.jobIdemHash[key] != reqHash {
			s.writeProblem(w, http.StatusConflict, "idempotency_conflict", "", "different payload")
			return
		}
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(s.jobs[existingID])
		return
	}
	if grant.JobsUsed >= grant.MaxJobs {
		s.writeProblem(w, http.StatusTooManyRequests, "budget_exhausted", "", "no scans left in grant")
		return
	}
	grant.JobsUsed++
	id := fmt.Sprintf("job_%d", len(s.jobs)+1)
	state := "succeeded"
	obsID := fmt.Sprintf("obs_sim_%d", len(s.jobs)+1)
	if s.holdQueuedJobs {
		state = "queued"
		obsID = ""
	}
	job := &Job{
		ID: id, Kind: "commissioned", State: state, ProfileID: req.ProfileID,
		RequestedAt: time.Now().UTC(), ObservationID: obsID, GrantID: grant.ID,
		AgentID: grant.AgentID, TeamID: grant.TeamID, RunID: grant.RunID,
	}
	s.jobs[id] = job
	s.jobIdem[key] = id
	s.jobIdemHash[key] = reqHash
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(job)
}

func (s *simStation) handleEvents(w http.ResponseWriter, r *http.Request) {
	after := r.URL.Query().Get("after")
	start := 0
	if after != "" {
		found := -1
		for i, ev := range s.events {
			if ev.Cursor == after {
				found = i
				break
			}
		}
		if found == -1 || found < s.expiredBeforeIndex {
			w.Header().Set("Content-Type", "application/problem+json")
			w.WriteHeader(http.StatusGone)
			_ = json.NewEncoder(w).Encode(Problem{
				Status: 410, Code: "cursor_expired", Title: "cursor expired",
				OldestCursor: s.events[s.expiredBeforeIndex].Cursor, MissedEvents: 2,
			})
			return
		}
		start = found + 1
	}
	slice := s.events[start:]
	next := after
	if len(s.events) > 0 {
		next = s.events[len(s.events)-1].Cursor
	}
	_ = json.NewEncoder(w).Encode(EventPage{Events: slice, NextCursor: next, HasMore: false})
}
