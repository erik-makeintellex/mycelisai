package server

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/mycelis/core/internal/mcp"
	"github.com/mycelis/core/pkg/protocol"
)

func TestInferMutationTools_DoesNotMisclassifyReadOnlyMCPQuestions(t *testing.T) {
	readOnly := []string{
		"what mcp are installed",
		"what mcps are installed?",
		"which mcp servers are connected?",
		"list installed mcp tools",
		"show configured mcps",
	}
	for _, prompt := range readOnly {
		if tools := inferMutationToolsFromText(prompt); len(tools) != 0 {
			t.Fatalf("prompt %q inferred mutation tools %v, want none", prompt, tools)
		}
		if !isMCPInventoryQuestion(prompt) {
			t.Fatalf("prompt %q should match isMCPInventoryQuestion", prompt)
		}
	}

	mutating := []string{
		"install github mcp",
		"connect fetch mcp",
		"enable mcp filesystem",
	}
	for _, prompt := range mutating {
		tools := inferMutationToolsFromText(prompt)
		if len(tools) == 0 || tools[0] != "delegate" {
			t.Fatalf("mutating prompt %q inferred %v, want [delegate]", prompt, tools)
		}
		if isMCPInventoryQuestion(prompt) {
			t.Fatalf("mutating prompt %q must not match isMCPInventoryQuestion", prompt)
		}
	}
}

func TestHandleChat_WhatMCPAreInstalledReturnsDirectInventoryAnswer(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	srvID := uuid.New()
	toolID := uuid.New()
	now := time.Now().UTC()

	mock.ExpectQuery("SELECT id, name, transport, command, args, env, url, headers, status, error_message, created_at, updated_at FROM mcp_servers").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "name", "transport", "command", "args", "env", "url", "headers", "status", "error_message", "created_at", "updated_at",
		}).AddRow(srvID, "filesystem", "stdio", "npx", []byte(`["-y","@modelcontextprotocol/server-filesystem"]`), []byte(`{}`), "", []byte(`{}`), "connected", nil, now, now))

	mock.ExpectQuery("SELECT t\\.id, t\\.server_id, t\\.name, t\\.description, t\\.input_schema").
		WithArgs(srvID).
		WillReturnRows(sqlmock.NewRows([]string{"id", "server_id", "name", "description", "input_schema"}).
			AddRow(toolID, srvID, "list_directory", "List directory contents", []byte(`{}`)))

	s := newTestServer()
	s.MCP = mcp.NewService(db)
	mux := setupMux(t, "POST /api/v1/chat", s.HandleChat)

	rr := doRequest(t, mux, http.MethodPost, "/api/v1/chat", `{"messages":[{"role":"user","content":"what mcp are installed"}]}`)
	assertStatus(t, rr, http.StatusOK)

	var resp struct {
		OK   bool                 `json:"ok"`
		Data protocol.CTSEnvelope `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Data.Mode != protocol.ModeAnswer {
		t.Fatalf("mode = %q, want %q (must not emit broken proposal)", resp.Data.Mode, protocol.ModeAnswer)
	}
	var payload protocol.ChatResponsePayload
	if err := json.Unmarshal(resp.Data.Payload, &payload); err != nil {
		t.Fatalf("decode payload: %v", err)
	}
	if payload.Proposal != nil {
		t.Fatalf("expected nil proposal for read-only MCP inventory question, got %+v", payload.Proposal)
	}
	if !strings.Contains(payload.Text, "**filesystem**") || !strings.Contains(payload.Text, "list_directory") {
		t.Fatalf("expected live server and tool names in reply, got: %s", payload.Text)
	}
}
