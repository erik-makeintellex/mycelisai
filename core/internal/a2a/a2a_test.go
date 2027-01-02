package a2a

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mycelis/core/internal/runs"
	"github.com/mycelis/core/pkg/protocol"
)

func TestLoadStandingTeamSkills_ExcludesPromptsAndTopics(t *testing.T) {
	teamsDir := filepath.Join("..", "..", "config", "teams")
	skills, err := LoadStandingTeamSkills(teamsDir)
	if err != nil {
		t.Fatalf("LoadStandingTeamSkills: %v", err)
	}
	if len(skills) == 0 {
		t.Fatalf("expected standing team skills from %s", teamsDir)
	}
	foundArchitect := false
	for _, sk := range skills {
		if sk.ID == "prime-architect" {
			foundArchitect = true
		}
		if strings.Contains(sk.Description, "system_prompt") || strings.Contains(sk.Description, "swarm.team.") {
			t.Fatalf("skill %q leaked internal prompt or NATS topic: %s", sk.ID, sk.Description)
		}
	}
	if !foundArchitect {
		t.Fatalf("expected prime-architect standing team skill, got %+v", skills)
	}
}

func TestAgentCard_JWSSignVerifyAndTamperDetection(t *testing.T) {
	card := BuildAgentCard(CardConfig{
		Name:    "Mycelis Soma",
		BaseURL: "https://mycelis.example.test",
		Version: "1.2.7",
		OrgName: "Mycelis",
	}, []Skill{{ID: "prime-architect", Name: "Prime Architect", Description: "Architecture lead"}}, nil)

	if card.ProtocolVersion != SupportedVersion {
		t.Fatalf("expected protocolVersion %s, got %s", SupportedVersion, card.ProtocolVersion)
	}
	if len(card.SupportedInterfaces) != 2 {
		t.Fatalf("expected JSONRPC + HTTP+JSON interfaces, got %+v", card.SupportedInterfaces)
	}

	key := []byte("wave4-test-jws-signing-secret")
	if err := SignAgentCardJWS(card, key, "key-1"); err != nil {
		t.Fatalf("SignAgentCardJWS: %v", err)
	}
	if err := VerifyAgentCardJWS(card, key); err != nil {
		t.Fatalf("VerifyAgentCardJWS failed on valid card: %v", err)
	}

	// Tamper with card name -> signature MUST fail closed.
	card.Name = "Tampered Agent"
	if err := VerifyAgentCardJWS(card, key); err == nil {
		t.Fatalf("expected JWS verification failure after tampering")
	}
}

func TestValidateVersionAndRunStateMappingAndReplay(t *testing.T) {
	if err := ValidateVersionHeader(""); err == nil {
		t.Fatalf("expected missing A2A-Version to fail closed")
	}
	if err := ValidateVersionHeader("0.9"); err == nil {
		t.Fatalf("expected unsupported A2A-Version to fail closed")
	}
	if err := ValidateVersionHeader("1.0"); err != nil {
		t.Fatalf("expected A2A-Version 1.0 to pass, got %v", err)
	}

	cases := map[string]string{
		runs.StatusPending:       "SUBMITTED",
		runs.StatusRunning:       "WORKING",
		runs.StatusInputRequired: "INPUT_REQUIRED",
		runs.StatusAuthRequired:  "AUTH_REQUIRED",
		runs.StatusCompleted:     "COMPLETED",
		runs.StatusFailed:        "FAILED",
		runs.StatusCanceled:      "CANCELED",
		runs.StatusRejected:      "REJECTED",
	}
	for runStatus, want := range cases {
		if got := TaskStateForRun(runStatus); got != want {
			t.Fatalf("TaskStateForRun(%q) = %q, want %q", runStatus, got, want)
		}
	}

	now := time.Now().UTC()
	events := []protocol.MissionEventEnvelope{
		{ID: "ev-1", RunID: "run-1", EventType: protocol.EventMissionStarted, SourceAgent: "soma", EmittedAt: now},
		{ID: "ev-2", RunID: "run-1", EventType: protocol.EventArtifactCreated, SourceAgent: "prime-architect", EmittedAt: now},
		{ID: "ev-3", RunID: "run-1", EventType: protocol.EventMissionCompleted, SourceAgent: "soma", EmittedAt: now},
	}

	// Replay after ev-1 yields only ev-2 (artifactUpdate) and ev-3 (terminal statusUpdate).
	replayed := ReplayUpdatesFromEvents("run-1", "mission-1", events, "ev-1")
	if len(replayed) != 2 {
		t.Fatalf("expected 2 replayed frames after ev-1, got %d", len(replayed))
	}
	if _, ok := replayed[0].(ArtifactUpdateEvent); !ok {
		t.Fatalf("expected ArtifactUpdateEvent first, got %T", replayed[0])
	}
	finalUpd, ok := replayed[1].(StatusUpdateEvent)
	if !ok || finalUpd.Status.State != "COMPLETED" || !finalUpd.Final {
		t.Fatalf("expected terminal COMPLETED statusUpdate, got %+v", replayed[1])
	}
}
