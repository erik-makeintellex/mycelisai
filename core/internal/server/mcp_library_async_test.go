package server

import (
	"net/http"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/mycelis/core/internal/mcp"
)

func TestHandleMCPLibraryInstall_ReturnsInstallingWhenColdConnectExceedsInlineWait(t *testing.T) {
	prevWait := mcpInstallInlineWait
	mcpInstallInlineWait = 15 * time.Millisecond
	defer func() { mcpInstallInlineWait = prevWait }()

	opt, mock := withMCPDB(t)
	s := newTestServer(opt, func(s *AdminServer) {
		s.MCPLibrary = &mcp.Library{
			Categories: []mcp.LibraryCategory{
				{
					Name: "Development",
					Servers: []mcp.LibraryEntry{
						{
							Name:      "slow-stdio",
							Transport: "stdio",
							Command:   "sleep",
							Args:      []string{"1"},
						},
					},
				},
			},
		}
	})
	now := time.Now()
	mock.ExpectQuery("INSERT INTO mcp_servers").
		WithArgs("slow-stdio", "stdio", "sleep", sqlmock.AnyArg(), sqlmock.AnyArg(), "", sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows(mcpServerColumns()).
			AddRow("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb", "slow-stdio", "stdio", "sleep", `["1"]`, `{}`, "", `{}`, "installed", nil, now, now))

	rr := doRequest(t, http.HandlerFunc(s.handleMCPLibraryInstall), "POST", "/api/v1/mcp/library/install", `{"name":"slow-stdio"}`)
	assertStatus(t, rr, http.StatusOK)

	var resp map[string]any
	assertJSON(t, rr, &resp)
	srv, ok := resp["server"].(map[string]any)
	if !ok {
		t.Fatalf("expected server map, got %T", resp["server"])
	}
	if srv["status"] != "installing" {
		t.Fatalf("server.status = %v, want installing", srv["status"])
	}
}
