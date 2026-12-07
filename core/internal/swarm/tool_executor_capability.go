package swarm

import (
	"fmt"
	"log"
	"strings"

	"github.com/google/uuid"
	"github.com/mycelis/core/internal/exchange"
	"github.com/mycelis/core/internal/governance"
	"github.com/mycelis/core/internal/mcp"
)

func buildInternalToolAllowlist(declaredTools []string) map[string]struct{} {
	allowed := make(map[string]struct{}, len(declaredTools))
	for _, raw := range declaredTools {
		name := strings.TrimSpace(raw)
		if name == "" || mcp.IsMCPRef(name) {
			continue
		}
		allowed[name] = struct{}{}
	}
	return allowed
}

func actorForAgentRole(role string) exchange.Actor {
	normalized := strings.TrimSpace(strings.ToLower(role))
	switch normalized {
	case "", "admin", "soma", "team_lead", "specialist", "review", "creative", "automation", "mcp", "viewer", "operator":
		return exchange.Actor{Role: normalized}
	case "lead", "operations_commander", "architect", "system_architect", "design_architect":
		return exchange.Actor{Role: "team_lead"}
	case "reviewer", "compliance_reviewer", "sentry", "verifier":
		return exchange.Actor{Role: "review"}
	case "coder", "builder", "writer", "analyst", "runbook_operator", "data_visualizer", "monitor", "worker", "assistant":
		return exchange.Actor{Role: "specialist"}
	default:
		if strings.HasSuffix(normalized, "_lead") {
			return exchange.Actor{Role: "team_lead"}
		}
		return exchange.Actor{Role: normalized}
	}
}

func (s *ScopedToolExecutor) internalToolAllowed(toolName string) bool {
	if s == nil || len(s.allowedInternal) == 0 {
		return false
	}
	_, ok := s.allowedInternal[strings.TrimSpace(toolName)]
	return ok
}

func (s *ScopedToolExecutor) mcpToolAllowed(serverID uuid.UUID, toolName string) bool {
	if s == nil || len(s.allowedMCP) == 0 || serverID == uuid.Nil {
		return false
	}
	serverName := s.serverDisplayName(serverID)
	for _, ref := range s.allowedMCP {
		if ref.MatchesTool(serverName, toolName) {
			return true
		}
	}
	return false
}

func (s *ScopedToolExecutor) serverDisplayName(serverID uuid.UUID) string {
	if s != nil && s.serverNames != nil {
		if serverName := s.serverNames[serverID]; serverName != "" {
			return serverName
		}
	}
	return serverID.String()
}

func (s *ScopedToolExecutor) authorizeTool(serverID uuid.UUID, toolName string, args map[string]any) error {
	isMCP := serverID != InternalServerID
	if isMCP {
		if !s.mcpToolAllowed(serverID, toolName) {
			return fmt.Errorf("tool %q (server %q) not authorized for this agent", toolName, s.serverDisplayName(serverID))
		}
	} else {
		if !s.internalToolAllowed(toolName) {
			return fmt.Errorf("internal tool %q not authorized for this agent", toolName)
		}
	}

	if err := s.checkCapability(toolName, isMCP); err != nil {
		return err
	}
	return s.checkGovernanceGuard(toolName, args)
}

func (s *ScopedToolExecutor) checkCapability(toolName string, isMCP bool) error {
	role := strings.TrimSpace(s.policy.Role)
	if role == "" {
		if s.policy.EnforceRole {
			log.Printf("DENY: capability gate blocked tool=%q team=%q agent=%q missing required agent role", toolName, s.policy.TeamID, s.policy.AgentID)
			return fmt.Errorf("tool %q denied: agent role is required for capability enforcement", toolName)
		}
		return nil
	}
	actor := actorForAgentRole(role)
	capDef, ok := exchange.CanUseCapabilityForTool(actor, toolName, isMCP)
	if ok {
		return nil
	}
	if capDef.ID == "" {
		log.Printf("DENY: capability gate blocked unmapped tool=%q team=%q agent=%q role=%q", toolName, s.policy.TeamID, s.policy.AgentID, role)
		return fmt.Errorf("tool %q denied: unmapped capability for role %q", toolName, role)
	}
	log.Printf("DENY: capability gate blocked tool=%q capability=%q team=%q agent=%q role=%q", toolName, capDef.ID, s.policy.TeamID, s.policy.AgentID, role)
	return fmt.Errorf("tool %q denied: role %q cannot use capability %q", toolName, role, capDef.ID)
}

func (s *ScopedToolExecutor) checkGovernanceGuard(toolName string, args map[string]any) error {
	if s == nil || s.policy.Guard == nil {
		return nil
	}
	action := s.policy.Guard.EvaluateToolCall(s.policy.TeamID, s.policy.AgentID, toolName, args)
	switch action {
	case governance.ActionAllow:
		return nil
	case governance.ActionRequireApproval:
		log.Printf("HALT: governance guard requires approval for tool=%q team=%q agent=%q", toolName, s.policy.TeamID, s.policy.AgentID)
		return fmt.Errorf("tool %q blocked by governance policy: approval required (team=%q agent=%q)", toolName, s.policy.TeamID, s.policy.AgentID)
	default:
		log.Printf("DENY: governance guard denied tool=%q team=%q agent=%q action=%q", toolName, s.policy.TeamID, s.policy.AgentID, action)
		return fmt.Errorf("tool %q denied by governance policy (team=%q agent=%q)", toolName, s.policy.TeamID, s.policy.AgentID)
	}
}
