package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/mycelis/core/pkg/protocol"
)

// requestContainsWordAny checks for whole-word matches so imperatives like
// "install" or "connect" do not falsely match past-participle inventory
// questions such as "what mcp are installed" or "which tools are connected".
func requestContainsWordAny(lower string, words []string) bool {
	if lower == "" {
		return false
	}
	for _, word := range words {
		if word == "" {
			continue
		}
		start := 0
		for {
			idx := strings.Index(lower[start:], word)
			if idx < 0 {
				break
			}
			pos := start + idx
			end := pos + len(word)
			leftOK := pos == 0 || !isWordChar(rune(lower[pos-1]))
			rightOK := end == len(lower) || !isWordChar(rune(lower[end]))
			if leftOK && rightOK {
				return true
			}
			start = pos + 1
		}
	}
	return false
}

func isWordChar(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

// isMCPInventoryQuestion recognizes read-only questions asking which MCP
// servers or MCP tools are currently installed, connected, or available.
func isMCPInventoryQuestion(text string) bool {
	lower := strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(stripQuotedMarkdownBlocks(text))), " "))
	if lower == "" {
		return false
	}
	normalized := strings.ReplaceAll(strings.ReplaceAll(lower, "’", "'"), "what's", "what is")
	normalized = strings.ReplaceAll(normalized, "whats", "what is")
	normalized = strings.TrimRight(normalized, "?.! ")

	hasMCPSubject := requestContainsWordAny(normalized, []string{"mcp", "mcps"}) ||
		strings.Contains(normalized, "mcp server") ||
		strings.Contains(normalized, "mcp tool")
	if !hasMCPSubject {
		return false
	}

	// Imperative install/configure/connect/enable requests remain mutations.
	if requestContainsWordAny(normalized, []string{"install", "enable", "connect", "configure", "remove", "delete", "uninstall"}) {
		return false
	}

	readOnlyCues := []string{
		"what", "which", "list", "show", "check", "installed", "connected",
		"available", "active", "running", "status", "have", "do we have",
	}
	return requestContainsWordAny(normalized, readOnlyCues)
}

func (s *AdminServer) buildMCPInventorySummaryText(ctx context.Context) string {
	if s.MCP == nil {
		return "## Installed MCP Servers\n\nMCP tooling is currently unavailable in this runtime."
	}
	servers, err := s.MCP.List(ctx)
	if err != nil {
		return fmt.Sprintf("## Installed MCP Servers\n\nUnable to read the MCP registry right now: %v", err)
	}
	if len(servers) == 0 {
		return "## Installed MCP Servers\n\nNo MCP servers are installed yet. Open **Resources → Connected Tools → Library** (`/resources?tab=tools`) to install curated servers such as `filesystem`, `fetch`, `memory`, or `sequential-thinking`."
	}

	var lines []string
	lines = append(lines, "## Installed MCP Servers", "")
	connectedCount := 0
	totalTools := 0

	for _, srv := range servers {
		tools, _ := s.MCP.ListTools(ctx, srv.ID)
		toolCount := len(tools)
		totalTools += toolCount
		if srv.Status == "connected" {
			connectedCount++
		}

		statusLabel := srv.Status
		if statusLabel == "" {
			statusLabel = "unknown"
		}
		line := fmt.Sprintf("- **%s** (`%s`) — **%s**, %d tool%s", srv.Name, srv.Transport, statusLabel, toolCount, pluralS(toolCount))
		if srv.Error != "" {
			line += fmt.Sprintf(" — *Error:* `%s`", srv.Error)
		}
		lines = append(lines, line)
		if toolCount > 0 {
			names := make([]string, 0, min(toolCount, 6))
			for i := 0; i < len(tools) && i < 6; i++ {
				names = append(names, "`"+tools[i].Name+"`")
			}
			more := ""
			if toolCount > 6 {
				more = fmt.Sprintf(", and %d more", toolCount-6)
			}
			lines = append(lines, fmt.Sprintf("  - Tools: %s%s", strings.Join(names, ", "), more))
		}
	}

	lines = append(lines, "", fmt.Sprintf("**Summary:** %d of %d installed MCP server%s connected (%d total tool%s available). Manage or retry servers in **Resources → Connected Tools** (`/resources?tab=tools`).",
		connectedCount, len(servers), pluralS(len(servers)), totalTools, pluralS(totalTools)))
	return strings.Join(lines, "\n")
}

func pluralS(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

func (s *AdminServer) respondMCPInventorySummary(w http.ResponseWriter, r *http.Request) {
	replyText := s.buildMCPInventorySummaryText(r.Context())
	auditEventID, _ := s.createAuditEvent(
		protocol.TemplateChatToAnswer, "admin",
		"MCP inventory summary",
		map[string]any{
			"actor":         "Soma",
			"user":          auditUserLabelFromRequest(r),
			"ask_class":     string(protocol.AskClassDirectAnswer),
			"action":        "answer_delivered",
			"result_status": "completed",
			"source_kind":   "system",
		},
	)
	chatPayload := protocol.ChatResponsePayload{
		Text:     replyText,
		AskClass: protocol.AskClassDirectAnswer,
		Provenance: &protocol.AnswerProvenance{
			ResolvedIntent:  "answer",
			PermissionCheck: "pass",
			PolicyDecision:  "allow",
			AuditEventID:    auditEventID,
		},
	}
	payloadBytes, _ := json.Marshal(chatPayload)
	envelope := protocol.CTSEnvelope{
		Meta:       protocol.CTSMeta{SourceNode: "admin", Timestamp: time.Now()},
		SignalType: protocol.SignalChatResponse,
		TrustScore: protocol.TrustScoreCognitive,
		Payload:    payloadBytes,
		TemplateID: protocol.TemplateChatToAnswer,
		Mode:       protocol.ModeAnswer,
	}
	respondAPIJSON(w, http.StatusOK, protocol.NewAPISuccess(envelope))
}
