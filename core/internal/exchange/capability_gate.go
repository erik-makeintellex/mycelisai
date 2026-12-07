package exchange

import "strings"

// CanUseCapability evaluates whether actor is authorized to use the registered
// capabilityID. Unknown or empty capability IDs fail closed (false), and actors
// without an allowed role (or admin scope) are denied.
func CanUseCapability(actor Actor, capabilityID string) (CapabilityDefinition, bool) {
	id := strings.TrimSpace(capabilityID)
	if id == "" {
		return CapabilityDefinition{}, false
	}
	capability, ok := CapabilityByID(id)
	if !ok {
		return CapabilityDefinition{}, false
	}
	normalized := normalizeActor(actor)
	if !normalized.IsAdmin() && normalized.Role == "" {
		return capability, false
	}
	if !canUseCapability(normalized, capability) {
		return capability, false
	}
	return capability, true
}

// CapabilityIDForTool maps a runtime internal or MCP tool name to a registered
// exchange capability ID from SeedCapabilities. Unmapped tools return "".
func CapabilityIDForTool(toolName string, isMCP bool) string {
	name := strings.TrimSpace(strings.ToLower(toolName))
	if name == "" {
		return ""
	}
	if isMCP {
		return capabilityIDForMCPTool(name)
	}
	return capabilityIDForInternalTool(name)
}

// CanUseCapabilityForTool resolves the registered capability for toolName and
// checks whether actor is authorized to invoke it. Unmapped tools fail closed.
func CanUseCapabilityForTool(actor Actor, toolName string, isMCP bool) (CapabilityDefinition, bool) {
	capabilityID := CapabilityIDForTool(toolName, isMCP)
	if capabilityID == "" {
		return CapabilityDefinition{}, false
	}
	return CanUseCapability(actor, capabilityID)
}

func capabilityIDForInternalTool(name string) string {
	switch name {
	case "consult_council",
		"list_teams",
		"list_missions",
		"get_system_status",
		"list_available_tools",
		"list_exchange_channels",
		"list_exchange_threads",
		"search_exchange_items",
		"publish_exchange_item",
		"list_catalogue",
		"search_memory",
		"recall",
		"temp_memory_read",
		"read_signals",
		"read_file",
		"recall_inception_recipes":
		return "text_output"
	case "create_team",
		"create_exchange_thread",
		"generate_blueprint",
		"research_for_blueprint",
		"store_conversation_template",
		"instantiate_conversation_template":
		return "planning"
	case "delegate", "delegate_task":
		return "review"
	case "write_file", "store_artifact":
		return "file_output"
	case "load_deployment_context",
		"promote_deployment_context",
		"remember",
		"temp_memory_write",
		"temp_memory_clear",
		"summarize_conversation",
		"store_inception_recipe":
		return "learning"
	case "web_search":
		return "browser_research"
	case "generate_image":
		return "media_generation"
	case "save_cached_image":
		return "media_output"
	case "publish_signal", "broadcast", "local_command":
		return "tool_execution"
	case "send_external_message":
		return "api_data_access"
	case "escalate":
		return "escalation"
	case "remote_exec", "node_exec":
		return "remote_node_execution"
	default:
		return ""
	}
}

func capabilityIDForMCPTool(name string) string {
	switch {
	case strings.Contains(name, "remote_node"), strings.Contains(name, "node_exec"):
		return "remote_node_execution"
	case strings.Contains(name, "image"),
		strings.Contains(name, "media"),
		strings.Contains(name, "render"),
		strings.Contains(name, "audio"),
		strings.Contains(name, "video"):
		return "media_generation"
	case strings.Contains(name, "fetch"),
		strings.Contains(name, "browse"),
		strings.Contains(name, "browser"),
		strings.Contains(name, "search"),
		strings.Contains(name, "scrape"),
		strings.Contains(name, "crawl"),
		strings.Contains(name, "web"):
		return "browser_research"
	case strings.Contains(name, "api"),
		strings.Contains(name, "http"),
		strings.Contains(name, "github"),
		strings.Contains(name, "slack"),
		strings.Contains(name, "email"),
		strings.Contains(name, "webhook"),
		strings.Contains(name, "issue"),
		strings.Contains(name, "post_"):
		return "api_data_access"
	default:
		return "tool_execution"
	}
}
