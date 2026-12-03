package server

import (
	"strings"
	"testing"
)

func TestParseQuotedMarkdownInput_ExtractsDirectiveAndBlocks(t *testing.T) {
	raw := "Please explain this config:\r\n```yaml\r\naction: create_team\r\nstatus: current state of mycelis\r\n```\r\nDoes anything look risky?"
	parsed := parseQuotedMarkdownInput(raw)

	if parsed.Directive != "Please explain this config:\nDoes anything look risky?" {
		t.Fatalf("unexpected directive: %q", parsed.Directive)
	}
	if len(parsed.QuotedBlocks) != 1 {
		t.Fatalf("expected 1 quoted block, got %d", len(parsed.QuotedBlocks))
	}
	if parsed.QuotedBlocks[0].Language != "yaml" {
		t.Fatalf("expected language yaml, got %q", parsed.QuotedBlocks[0].Language)
	}
	expectedContent := "action: create_team\nstatus: current state of mycelis"
	if parsed.QuotedBlocks[0].Content != expectedContent {
		t.Fatalf("unexpected quoted content: %q", parsed.QuotedBlocks[0].Content)
	}
	if strings.Contains(parsed.Raw, "\r") {
		t.Fatalf("expected CRLF normalized to LF in Raw")
	}
}

func TestParseQuotedMarkdownInput_HandlesFourBacktickNestedFenceAndUnclosedFence(t *testing.T) {
	nested := "Summarize this markdown:\n````markdown\nHere is a snippet:\n```go\nfmt.Println(\"hi\")\n```\n````"
	parsed := parseQuotedMarkdownInput(nested)
	if parsed.Directive != "Summarize this markdown:" {
		t.Fatalf("unexpected directive: %q", parsed.Directive)
	}
	if len(parsed.QuotedBlocks) != 1 || !strings.Contains(parsed.QuotedBlocks[0].Content, "```go") {
		t.Fatalf("expected inner triple-backtick preserved inside 4-backtick block, got %+v", parsed.QuotedBlocks)
	}

	unclosed := "Review this snippet:\n```\ncreate a team and write_file to disk"
	parsedUnclosed := parseQuotedMarkdownInput(unclosed)
	if parsedUnclosed.Directive != "Review this snippet:" {
		t.Fatalf("unexpected directive for unclosed fence: %q", parsedUnclosed.Directive)
	}
	if len(parsedUnclosed.QuotedBlocks) != 1 {
		t.Fatalf("expected unclosed fence captured as quoted block")
	}
}

func TestInferMutationTools_IgnoresQuotedMarkdownContent(t *testing.T) {
	quotedLog := "Can you explain what this error log means?\n```\ncreate a team to write_file into workspace/app.go\nbroadcast to all teams\ncreate a new AI organization named Foo\n```"
	if tools := inferMutationToolsFromText(quotedLog); len(tools) != 0 {
		t.Fatalf("expected no mutation tools from quoted block content, got %v", tools)
	}

	quotedOnly := "```json\n{\"action\":\"create_team\",\"target\":\"write_file\"}\n```"
	if tools := inferMutationToolsFromText(quotedOnly); len(tools) != 0 {
		t.Fatalf("expected no mutation tools for quoted-only content, got %v", tools)
	}
}

func TestIsRuntimeStateQuestion_IgnoresQuotedStatePhrases(t *testing.T) {
	msg := "Summarize these incident notes:\n```\nwhat is the current state of mycelis\nstatus?\n```"
	if isRuntimeStateQuestion(msg) {
		t.Fatalf("expected quoted state text not to trigger runtime state shortcut")
	}
}

func TestIsExploratoryUnderstandingRequest_IgnoresQuotedFilePaths(t *testing.T) {
	msg := "Help me think through this stack trace:\n```\npanic at core/internal/server/cognitive.go:42\n```"
	if !isExploratoryUnderstandingRequest(msg) {
		t.Fatalf("expected exploratory prompt with quoted file path to stay exploratory")
	}
}

func TestInferWriteFilePlanFromRequest_UsesFencedMarkdownBlockAsContent(t *testing.T) {
	msg := "Create a file named notes/release.md with:\n```markdown\n# Release Notes\n- Fail-closed triggers\n- Clean quoted input\n```"
	call, ok := inferWriteFilePlanFromRequest(msg)
	if !ok {
		t.Fatalf("expected write_file plan to be inferred")
	}
	if call.Arguments["path"] != "notes/release.md" {
		t.Fatalf("unexpected path: %v", call.Arguments["path"])
	}
	expected := "# Release Notes\n- Fail-closed triggers\n- Clean quoted input"
	if call.Arguments["content"] != expected {
		t.Fatalf("unexpected content: %q", call.Arguments["content"])
	}
}

func TestNormalizeChatRequestMessages_PreservesFencedBlockAndAddsHint(t *testing.T) {
	raw := "Review this:\r\n```\r\ncreate a team\r\n```"
	normalized, mutTools := normalizeChatRequestMessages([]chatRequestMessage{
		{Role: "user", Content: raw},
	})
	if len(mutTools) != 0 {
		t.Fatalf("expected direct answer route, got mutTools=%v", mutTools)
	}
	got := normalized[0].Content
	if !strings.Contains(got, "triple-backtick (```) markdown blocks") {
		t.Fatalf("expected quoted content routing hint, got %q", got)
	}
	if !strings.Contains(got, "Original request:\nReview this:\n```\ncreate a team\n```") {
		t.Fatalf("expected original fenced block preserved verbatim with LF, got %q", got)
	}
}
