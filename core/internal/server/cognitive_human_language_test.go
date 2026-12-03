package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHumanizeProgrammaticPermissionLabels_ReplacesProseCodesPreservesFencedCode(t *testing.T) {
	input := "I can use `write_file` and `delegate_task` with `organizations:*`, and your trigger needs `triggers:auto_execute`.\n```yaml\naction: write_file\nscope: organizations:*\n```"
	got := humanizeProgrammaticPermissionLabels(input)

	if strings.Contains(strings.Split(got, "```")[0], "`write_file`") {
		t.Fatalf("expected prose `write_file` replaced, got %q", got)
	}
	if !strings.Contains(got, "write files in workspace") || !strings.Contains(got, "assign work to a team") || !strings.Contains(got, "manage AI Organizations") {
		t.Fatalf("expected plain-English permission labels in prose, got %q", got)
	}
	if !strings.Contains(got, "```yaml\naction: write_file\nscope: organizations:*\n```") {
		t.Fatalf("expected fenced code block untouched, got %q", got)
	}
}

func TestIsPermissionsOrCapabilitiesQuestion(t *testing.T) {
	positives := []string{
		"What permissions do I have?",
		"list my permissions",
		"What permissions do you have?",
		"what can Soma do?",
		"What are your capabilities?",
		"what can you do",
	}
	for _, q := range positives {
		if !isPermissionsOrCapabilitiesQuestion(q) {
			t.Fatalf("expected %q to match permissions/capabilities question", q)
		}
	}

	negatives := []string{
		"What can you do to help me plan a multi-quarter enterprise GTM rollout?",
		"Review this:\n```\nwhat permissions do I have?\n```",
		"Create a file named notes.md",
	}
	for _, q := range negatives {
		if isPermissionsOrCapabilitiesQuestion(q) {
			t.Fatalf("expected %q NOT to match permissions/capabilities question", q)
		}
	}
}

func TestHandleChat_PermissionsQuestionReturnsPlainEnglishSummary(t *testing.T) {
	t.Setenv("MYCELIS_OPERATOR_API_KEY", "operator-key-111")
	srv := &AdminServer{}
	handler := AuthMiddleware("owner-key-000", http.HandlerFunc(srv.HandleChat))

	body := bytes.NewBufferString(`{"messages":[{"role":"user","content":"What permissions do I have?"}]}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/chat", body)
	req.Header.Set("Authorization", "Bearer operator-key-111")
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", rr.Code, rr.Body.String())
	}

	var envelope struct {
		OK   bool `json:"ok"`
		Data struct {
			Payload struct {
				Text string `json:"text"`
			} `json:"payload"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	text := envelope.Data.Payload.Text
	if !strings.Contains(text, "Your Role: Operator") {
		t.Fatalf("expected Operator role heading, got %q", text)
	}
	if !strings.Contains(text, "Manage AI Organizations") || !strings.Contains(text, "Create and manage workspace files") {
		t.Fatalf("expected human-readable permissions, got %q", text)
	}
	for _, forbidden := range []string{"organizations:*", "artifacts:*", "write_file", "delegate_task"} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("expected no programmatic code %q in permissions response, got %q", forbidden, text)
		}
	}
}
