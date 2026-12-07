package exchange

import "testing"

func TestCanUseCapability_FailsClosedOnUnknownAndEmpty(t *testing.T) {
	if _, ok := CanUseCapability(Actor{Role: "admin", Scopes: []string{"*"}}, "nonexistent_capability"); ok {
		t.Fatal("expected unknown capability to fail closed even for admin")
	}
	if _, ok := CanUseCapability(Actor{Role: "soma"}, ""); ok {
		t.Fatal("expected empty capability ID to fail closed")
	}
	if _, ok := CanUseCapability(Actor{}, "text_output"); ok {
		t.Fatal("expected empty actor role to fail closed")
	}
	if _, ok := CanUseCapability(Actor{Role: "viewer"}, "text_output"); ok {
		t.Fatal("expected unauthorized viewer role to fail closed")
	}
}

func TestCanUseCapability_EnforcesDefaultAllowedRoles(t *testing.T) {
	tests := []struct {
		name         string
		actor        Actor
		capabilityID string
		wantAllowed  bool
	}{
		{
			name:         "specialist allowed text_output",
			actor:        Actor{Role: "specialist"},
			capabilityID: "text_output",
			wantAllowed:  true,
		},
		{
			name:         "specialist allowed file_output",
			actor:        Actor{Role: "specialist"},
			capabilityID: "file_output",
			wantAllowed:  true,
		},
		{
			name:         "specialist denied tool_execution",
			actor:        Actor{Role: "specialist"},
			capabilityID: "tool_execution",
			wantAllowed:  false,
		},
		{
			name:         "specialist denied api_data_access",
			actor:        Actor{Role: "specialist"},
			capabilityID: "api_data_access",
			wantAllowed:  false,
		},
		{
			name:         "team_lead allowed tool_execution",
			actor:        Actor{Role: "team_lead"},
			capabilityID: "tool_execution",
			wantAllowed:  true,
		},
		{
			name:         "creative allowed media_generation",
			actor:        Actor{Role: "creative"},
			capabilityID: "media_generation",
			wantAllowed:  true,
		},
		{
			name:         "review denied file_output",
			actor:        Actor{Role: "review"},
			capabilityID: "file_output",
			wantAllowed:  false,
		},
		{
			name:         "admin allowed remote_node_execution",
			actor:        Actor{Role: "admin"},
			capabilityID: "remote_node_execution",
			wantAllowed:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			capDef, ok := CanUseCapability(tt.actor, tt.capabilityID)
			if ok != tt.wantAllowed {
				t.Fatalf("CanUseCapability(%+v, %q) = %v, want %v", tt.actor, tt.capabilityID, ok, tt.wantAllowed)
			}
			if capDef.ID != tt.capabilityID {
				t.Fatalf("returned capability ID = %q, want %q", capDef.ID, tt.capabilityID)
			}
		})
	}
}

func TestCapabilityIDForTool_MapsToRegisteredCapabilities(t *testing.T) {
	internalTools := []string{
		"consult_council", "delegate_task", "create_team", "list_teams",
		"list_missions", "get_system_status", "list_available_tools",
		"list_exchange_channels", "list_exchange_threads", "search_exchange_items",
		"create_exchange_thread", "publish_exchange_item", "generate_blueprint",
		"research_for_blueprint", "list_catalogue", "search_memory", "web_search",
		"load_deployment_context", "promote_deployment_context", "remember",
		"recall", "temp_memory_write", "temp_memory_read", "temp_memory_clear",
		"summarize_conversation", "store_artifact", "publish_signal", "broadcast",
		"send_external_message", "read_signals", "read_file", "write_file",
		"local_command", "generate_image", "save_cached_image",
		"store_inception_recipe", "recall_inception_recipes",
		"store_conversation_template", "instantiate_conversation_template",
	}

	for _, tool := range internalTools {
		capID := CapabilityIDForTool(tool, false)
		if capID == "" {
			t.Fatalf("internal tool %q did not map to a capability ID", tool)
		}
		if _, ok := CapabilityByID(capID); !ok {
			t.Fatalf("internal tool %q mapped to unregistered capability %q", tool, capID)
		}
	}

	mcpExpectations := map[string]string{
		"fetch_url":       "browser_research",
		"brave_search":    "browser_research",
		"generate_image":  "media_generation",
		"github_create_issue": "api_data_access",
		"read_file":       "tool_execution",
		"remote_node_run": "remote_node_execution",
	}
	for tool, wantCap := range mcpExpectations {
		got := CapabilityIDForTool(tool, true)
		if got != wantCap {
			t.Fatalf("MCP tool %q mapped to %q, want %q", tool, got, wantCap)
		}
		if _, ok := CapabilityByID(got); !ok {
			t.Fatalf("MCP tool %q mapped to unregistered capability %q", tool, got)
		}
	}
}

func TestCanUseCapabilityForTool_FailsClosedOnUnmappedInternalTool(t *testing.T) {
	if _, ok := CanUseCapabilityForTool(Actor{Role: "admin", Scopes: []string{"*"}}, "unregistered_tool", false); ok {
		t.Fatal("expected unmapped internal tool to fail closed")
	}
	if _, ok := CanUseCapabilityForTool(Actor{Role: "soma"}, "", true); ok {
		t.Fatal("expected empty MCP tool name to fail closed")
	}
	if capDef, ok := CanUseCapabilityForTool(Actor{Role: "specialist"}, "local_command", false); ok || capDef.ID != "tool_execution" {
		t.Fatalf("expected specialist to be denied local_command (tool_execution), got ok=%v cap=%q", ok, capDef.ID)
	}
	if capDef, ok := CanUseCapabilityForTool(Actor{Role: "team_lead"}, "fetch_url", true); !ok || capDef.ID != "browser_research" {
		t.Fatalf("expected team_lead to be allowed MCP fetch_url (browser_research), got ok=%v cap=%q", ok, capDef.ID)
	}
}
