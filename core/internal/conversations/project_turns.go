package conversations

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/mycelis/core/pkg/protocol"
)

// LogProjectTurn persists a conversation turn linked to an authorized project_id.
// Falls back cleanly to LogTurn when projectID is empty so legacy unscoped turns stay untouched.
func (s *Store) LogProjectTurn(ctx context.Context, projectID string, turn protocol.ConversationTurnData) (string, error) {
	trimmedProject := strings.TrimSpace(projectID)
	if trimmedProject == "" {
		return s.LogTurn(ctx, turn)
	}
	if s == nil || s.db == nil {
		return "", fmt.Errorf("conversations: database not available")
	}

	id := uuid.New().String()
	now := time.Now()
	if turn.TenantID == "" {
		turn.TenantID = "default"
	}
	if turn.SessionID == "" {
		turn.SessionID = uuid.New().String()
	}

	var toolArgsJSON []byte
	if len(turn.ToolArgs) > 0 {
		if b, err := json.Marshal(turn.ToolArgs); err == nil {
			toolArgsJSON = b
		}
	}

	_, err := s.db.ExecContext(ctx, `
		INSERT INTO conversation_turns
			(id, run_id, session_id, tenant_id, project_id, agent_id, team_id, turn_index, role, content,
			 provider_id, model_used, tool_name, tool_args, parent_turn_id, consultation_of, created_at)
		VALUES ($1::uuid, NULLIF($2,'')::uuid, $3::uuid, $4, $5::uuid, $6, NULLIF($7,''), $8, $9, $10,
		        NULLIF($11,''), NULLIF($12,''), NULLIF($13,''), $14, NULLIF($15,'')::uuid, NULLIF($16,''), $17)
	`, id, turn.RunID, turn.SessionID, turn.TenantID, trimmedProject, turn.AgentID, turn.TeamID,
		turn.TurnIndex, turn.Role, turn.Content,
		turn.ProviderID, turn.ModelUsed, turn.ToolName, toolArgsJSON,
		turn.ParentTurnID, turn.ConsultationOf, now)
	if err != nil {
		return "", fmt.Errorf("conversations: persist project turn failed: %w", err)
	}
	return id, nil
}

// GetProjectSessionTurns returns turns strictly scoped to (tenant_id, project_id, session_id)
// so a session_id cannot retrieve turns belonging to another project or tenant.
func (s *Store) GetProjectSessionTurns(ctx context.Context, tenantID, projectID, sessionID string) ([]ConversationTurn, error) {
	if s == nil || s.db == nil {
		return nil, fmt.Errorf("conversations: database not available")
	}
	if strings.TrimSpace(tenantID) == "" {
		tenantID = "default"
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, COALESCE(run_id::text, ''), session_id, tenant_id, agent_id,
		       COALESCE(team_id, ''), turn_index, role, content,
		       COALESCE(provider_id, ''), COALESCE(model_used, ''),
		       COALESCE(tool_name, ''), COALESCE(tool_args::text, ''),
		       COALESCE(parent_turn_id::text, ''), COALESCE(consultation_of, ''),
		       created_at
		FROM conversation_turns
		WHERE tenant_id = $1 AND project_id = $2::uuid AND session_id = $3::uuid
		ORDER BY turn_index ASC
	`, tenantID, strings.TrimSpace(projectID), strings.TrimSpace(sessionID))
	if err != nil {
		return nil, fmt.Errorf("conversations: project session query failed: %w", err)
	}
	defer rows.Close()
	return scanTurns(rows)
}
