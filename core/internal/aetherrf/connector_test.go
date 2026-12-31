package aetherrf

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"strings"
	"testing"
	"time"
)

func newTestService(sim *simStation) *Service {
	svc := NewService(Config{
		BaseURL:           sim.URL(),
		Secret:            sim.brokerSecret,
		DefaultProfiles:   []string{"fm_baseline"},
		HTTPTimeout:       5 * time.Second,
		DefaultGrantTTL:   900,
		DefaultMaxJobs:    2,
		DiscussionTimeout: 5 * time.Second,
		DiscussionPollGap: 10 * time.Millisecond,
	}, nil, nil, nil)
	svc.client.retryDelay = 5 * time.Millisecond
	svc.busyBackoff = 5 * time.Millisecond
	return svc
}

func TestDoneWhen_BrokerMeAndSimulatedMCPScan(t *testing.T) {
	sim := newSimStation("brk_super_secret_001")
	defer sim.Close()
	svc := newTestService(sim)
	ctx := context.Background()

	// 1. GET /v1/me shows kind "broker" and expected scopes.
	me, err := svc.Client().GetMe(ctx, svc.cfg.Secret)
	if err != nil {
		t.Fatalf("GetMe: %v", err)
	}
	if me.Kind != "broker" || !containsString(me.Scopes, "observe") || !containsString(me.Scopes, "discuss") {
		t.Fatalf("unexpected /v1/me: %+v", me)
	}

	// 2. Agent with a grant reads status over MCP, scans once, sees observation_id & simulated.
	opts := MintOptions{AgentID: "scout", TeamID: "rf", RunID: "run-1", Scopes: []string{"observe", "submit", "cancel"}, Profiles: []string{"fm_baseline"}, MaxJobs: 2}
	statusRes, err := svc.CallAgentMCPTool(ctx, opts, "aetherrf_get_status", nil)
	if err != nil {
		t.Fatalf("MCP status call: %v", err)
	}
	if !statusRes.Simulated || statusRes.Mode != ModeSimulation {
		t.Fatalf("expected simulated status result, got %+v", statusRes)
	}

	scanRes, err := svc.CallAgentMCPTool(ctx, opts, "aetherrf_submit_scan", map[string]any{"profile_id": "fm_baseline", "idempotency_key": "run-1-mcp-scan-1"})
	if err != nil {
		t.Fatalf("MCP scan call: %v", err)
	}
	if scanRes.ObservationID != "obs_sim_mcp_1" || !scanRes.Simulated {
		t.Fatalf("expected observation_id and simulated=true, got %+v", scanRes)
	}
	if sim.seenOriginHeader {
		t.Fatal("MCP client must never send an Origin header")
	}
}

func TestDoneWhen_IdempotentScanRetryAndBudgetExhausted(t *testing.T) {
	sim := newSimStation("brk_super_secret_002")
	defer sim.Close()
	svc := newTestService(sim)
	ctx := context.Background()

	lease, err := svc.Grants().MintForRun(ctx, MintOptions{
		AgentID: "scout", TeamID: "rf", RunID: "run-budget",
		Scopes: []string{"observe", "submit", "cancel"}, Profiles: []string{"fm_baseline"}, MaxJobs: 2,
	})
	if err != nil {
		t.Fatalf("MintForRun: %v", err)
	}

	// Inject transient 503 on first POST, then repeat same key twice -> still ONE job.
	sim.injectNextJob503 = true
	job1, err := svc.Client().SubmitJob(ctx, lease.Token(), "run-budget-scan-1", JobRequest{ProfileID: "fm_baseline", StartWithinSeconds: 120})
	if err != nil {
		t.Fatalf("SubmitJob #1 after 503 retry: %v", err)
	}
	job1Again, err := svc.Client().SubmitJob(ctx, lease.Token(), "run-budget-scan-1", JobRequest{ProfileID: "fm_baseline", StartWithinSeconds: 120})
	if err != nil {
		t.Fatalf("SubmitJob #1 repeat: %v", err)
	}
	if job1.ID != job1Again.ID {
		t.Fatalf("same Idempotency-Key produced two jobs: %s vs %s", job1.ID, job1Again.ID)
	}

	// Second distinct scan succeeds (uses job 2 of 2).
	if _, err := svc.Client().SubmitJob(ctx, lease.Token(), "run-budget-scan-2", JobRequest{ProfileID: "fm_baseline", StartWithinSeconds: 120}); err != nil {
		t.Fatalf("SubmitJob #2: %v", err)
	}

	// Third scan hits 429 budget_exhausted with NO retry loop (exactly 1 attempt).
	before := sim.jobPostAttempts
	_, err = svc.Client().SubmitJob(ctx, lease.Token(), "run-budget-scan-3", JobRequest{ProfileID: "fm_baseline", StartWithinSeconds: 120})
	if !errors.Is(err, ErrBudgetExhausted) {
		t.Fatalf("expected ErrBudgetExhausted (429), got %v", err)
	}
	if delta := sim.jobPostAttempts - before; delta != 1 {
		t.Fatalf("429 budget_exhausted retried! attempts=%d, want 1", delta)
	}
}

func TestDoneWhen_RevokeGrantCancelsWaitingScanAndReturns401(t *testing.T) {
	sim := newSimStation("brk_super_secret_003")
	sim.holdQueuedJobs = true
	defer sim.Close()
	svc := newTestService(sim)
	ctx := context.Background()

	lease, err := svc.Grants().MintForRun(ctx, MintOptions{
		AgentID: "scout", TeamID: "rf", RunID: "run-revoke",
		Scopes: []string{"observe", "submit", "cancel"}, Profiles: []string{"fm_baseline"}, MaxJobs: 2,
	})
	if err != nil {
		t.Fatalf("MintForRun: %v", err)
	}
	savedToken := lease.Token()

	job, err := svc.Client().SubmitJob(ctx, savedToken, "run-revoke-scan-1", JobRequest{ProfileID: "fm_baseline", StartWithinSeconds: 120})
	if err != nil || job.State != "queued" {
		t.Fatalf("expected queued job, got %+v err=%v", job, err)
	}

	count, err := svc.Grants().RevokeForRun(ctx, "run-revoke")
	if err != nil || count != 1 {
		t.Fatalf("RevokeForRun count=%d err=%v", count, err)
	}

	// Agent using the revoked token gets 401 and no retry.
	if _, err := svc.Client().GetMe(ctx, savedToken); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("expected 401 ErrUnauthenticated after revoke, got %v", err)
	}

	// Waiting scan was cancelled on the station.
	afterJob, err := svc.Client().GetJob(ctx, svc.cfg.Secret, job.ID)
	if err != nil || afterJob.State != "cancelled" {
		t.Fatalf("expected waiting job cancelled after grant revoke, got %+v err=%v", afterJob, err)
	}
}

func TestDoneWhen_DiscussionSourcesFallbackAndNoModel(t *testing.T) {
	sim := newSimStation("brk_super_secret_004")
	sim.rejectWaitSeconds = true // exercise [NEXT] 400 fallback to polling without wait_seconds
	defer sim.Close()
	svc := newTestService(sim)
	ctx := context.Background()

	// operate=true without explicit approval is blocked.
	if _, err := svc.AskStation(ctx, AskInput{Question: "Scan now?", Operate: true}); !errors.Is(err, ErrOperateApproval) {
		t.Fatalf("expected ErrOperateApproval, got %v", err)
	}

	// Valid question returns joined text, marked claims, sources, proposals (may_start=false), simulated=true.
	res, err := svc.AskStation(ctx, AskInput{Question: "What stands out?", ObservationID: "obs_sim_001", RunID: "run-ask"})
	if err != nil {
		t.Fatalf("AskStation: %v", err)
	}
	if !res.Simulated || !res.InterpretationNotEvidence || !strings.Contains(res.AnswerText, "98.5 MHz") {
		t.Fatalf("unexpected AskResult: %+v", res)
	}
	if len(res.MarkedClaims) != 2 || len(res.Sources) != 1 || len(res.Proposals) != 1 || res.Proposals[0].MayStart {
		t.Fatalf("expected 2 marked claims, 1 source, 1 non-startable proposal; got %+v", res)
	}

	// With no model connected, user gets typed InvalidStateError(no_model) and status still works.
	sim.modelConnected = false
	_, err = svc.AskStation(ctx, AskInput{Question: "Still there?", RunID: "run-ask-2"})
	var invErr *InvalidStateError
	if !errors.As(err, &invErr) || !invErr.IsNoModel() {
		t.Fatalf("expected InvalidStateError(no_model), got %v", err)
	}
	snap := svc.StatusSnapshot(ctx)
	if !snap.Reachable || snap.ModelAvailable {
		t.Fatalf("station should stay reachable with ModelAvailable=false, got %+v", snap)
	}
}

func TestDoneWhen_OfflineResilienceAndCursorResume(t *testing.T) {
	sim := newSimStation("brk_super_secret_005")
	defer sim.Close()
	var seen []Event
	svc := NewService(Config{BaseURL: sim.URL(), Secret: sim.brokerSecret, HTTPTimeout: 2 * time.Second}, nil, nil, func(_ context.Context, ev Event) {
		seen = append(seen, ev)
	})
	svc.client.retryDelay = 5 * time.Millisecond
	ctx := context.Background()

	// Initial poll records cur_2.
	if _, err := svc.Follower().PollOnce(ctx, ModeSimulation); err != nil {
		t.Fatalf("initial PollOnce: %v", err)
	}
	if st := svc.Follower().State(ctx); st.Cursor != "cur_2" {
		t.Fatalf("expected cursor cur_2, got %+v", st)
	}

	// Switch station off: status reports offline cleanly; follower preserves cursor.
	sim.offline = true
	snap := svc.StatusSnapshot(ctx)
	if snap.Reachable {
		t.Fatal("expected Reachable=false while station is off")
	}
	if _, err := svc.Follower().PollOnce(ctx, ModeSimulation); err == nil {
		t.Fatal("expected transient error while station offline")
	}

	// Station returns with new events AND an expired cursor gap -> resumes from oldest_cursor (cur_3) and delivers cur_4 marked replayed.
	sim.offline = false
	sim.mu.Lock()
	sim.events = append(sim.events,
		Event{Cursor: "cur_3", Type: "observation.recorded", OccurredAt: time.Now().UTC(), ObservationID: "obs_sim_003", Data: map[string]any{"mode": ModeSimulation}},
		Event{Cursor: "cur_4", Type: "observation.recorded", OccurredAt: time.Now().UTC(), ObservationID: "obs_sim_004", Data: map[string]any{"mode": ModeSimulation}},
	)
	sim.expiredBeforeIndex = 2
	sim.mu.Unlock()

	recovered, err := svc.Follower().PollOnce(ctx, ModeSimulation)
	if err != nil {
		t.Fatalf("recovery PollOnce: %v", err)
	}
	st := svc.Follower().State(ctx)
	if st.Cursor != "cur_4" || st.GapsRecorded != 1 {
		t.Fatalf("expected cursor cur_4 and 1 recorded gap, got %+v", st)
	}
	if len(recovered) != 1 || recovered[0].Cursor != "cur_4" || !recovered[0].Replayed || !recovered[0].Simulated {
		t.Fatalf("expected replayed simulated event cur_4 after gap recovery, got %+v", recovered)
	}
}

func TestDoneWhen_ZeroSecretOrTokenLeakage(t *testing.T) {
	const brokerSecret = "brk_NEVER_LEAK_THIS_SECRET_999"
	sim := newSimStation(brokerSecret)
	defer sim.Close()
	svc := newTestService(sim)
	ctx := context.Background()

	var logBuf bytes.Buffer
	origOut := log.Writer()
	log.SetOutput(&logBuf)
	defer log.SetOutput(origOut)

	lease, err := svc.Grants().MintForRun(ctx, MintOptions{
		AgentID: "scout", TeamID: "rf", RunID: "run-leak",
		Scopes: []string{"observe", "submit"}, Profiles: []string{"fm_baseline"}, MaxJobs: 1,
	})
	if err != nil {
		t.Fatalf("MintForRun: %v", err)
	}
	grantToken := lease.Token()

	snap := svc.StatusSnapshot(ctx)
	mcpRes, _ := svc.CallAgentMCPTool(ctx, MintOptions{AgentID: "scout", TeamID: "rf", RunID: "run-leak", Scopes: []string{"observe"}}, "aetherrf_get_status", nil)
	askRes, _ := svc.AskStation(ctx, AskInput{Question: "Summary?", RunID: "run-leak"})

	cfgJSON, _ := json.Marshal(svc.Client().Config())
	snapJSON, _ := json.Marshal(snap)
	mcpJSON, _ := json.Marshal(mcpRes)
	askJSON, _ := json.Marshal(askRes)

	corpus := strings.Join([]string{
		svc.Client().Config().String(),
		string(cfgJSON),
		string(snapJSON),
		string(mcpJSON),
		string(askJSON),
		logBuf.String(),
	}, "\n")

	if strings.Contains(corpus, brokerSecret) {
		t.Fatal("AETHERRF_SECRET leaked into output or logs")
	}
	if grantToken != "" && strings.Contains(corpus, grantToken) {
		t.Fatal("grant token leaked into output or logs")
	}
}
