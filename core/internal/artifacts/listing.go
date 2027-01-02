package artifacts

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

const artifactSelectCols = `
	SELECT id, mission_id, team_id, agent_id, trace_id, artifact_type,
	       title, content_type, content, file_path, file_size_bytes,
	       metadata, trust_score, status, created_at
	FROM artifacts`

// ListByMission returns artifacts for a specific mission within caller tenant.
func (s *Service) ListByMission(ctx context.Context, missionID uuid.UUID, limit int) ([]Artifact, error) {
	if limit <= 0 {
		limit = 50
	}
	var out []Artifact
	err := s.withTenantQueryer(ctx, "", func(q artifactQueryer, _ string) error {
		rows, qErr := q.QueryContext(ctx, artifactSelectCols+`
			WHERE mission_id = $1
			ORDER BY created_at DESC
			LIMIT $2
		`, missionID, limit)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		out, qErr = scanArtifacts(rows)
		return qErr
	})
	if err != nil {
		return nil, fmt.Errorf("list by mission: %w", err)
	}
	return out, nil
}

// ListByTeam returns artifacts for a specific team within caller tenant.
func (s *Service) ListByTeam(ctx context.Context, teamID uuid.UUID, limit int) ([]Artifact, error) {
	if limit <= 0 {
		limit = 50
	}
	var out []Artifact
	err := s.withTenantQueryer(ctx, "", func(q artifactQueryer, _ string) error {
		rows, qErr := q.QueryContext(ctx, artifactSelectCols+`
			WHERE team_id = $1
			ORDER BY created_at DESC
			LIMIT $2
		`, teamID, limit)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		out, qErr = scanArtifacts(rows)
		return qErr
	})
	if err != nil {
		return nil, fmt.Errorf("list by team: %w", err)
	}
	return out, nil
}

// ListByAgent returns artifacts for a specific agent within caller tenant.
func (s *Service) ListByAgent(ctx context.Context, agentID string, limit int) ([]Artifact, error) {
	if limit <= 0 {
		limit = 50
	}
	var out []Artifact
	err := s.withTenantQueryer(ctx, "", func(q artifactQueryer, _ string) error {
		rows, qErr := q.QueryContext(ctx, artifactSelectCols+`
			WHERE agent_id = $1
			ORDER BY created_at DESC
			LIMIT $2
		`, agentID, limit)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		out, qErr = scanArtifacts(rows)
		return qErr
	})
	if err != nil {
		return nil, fmt.Errorf("list by agent: %w", err)
	}
	return out, nil
}

// ListRecent returns the most recent artifacts within caller tenant.
func (s *Service) ListRecent(ctx context.Context, limit int) ([]Artifact, error) {
	if limit <= 0 {
		limit = 50
	}
	var out []Artifact
	err := s.withTenantQueryer(ctx, "", func(q artifactQueryer, _ string) error {
		rows, qErr := q.QueryContext(ctx, artifactSelectCols+`
			ORDER BY created_at DESC
			LIMIT $1
		`, limit)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		out, qErr = scanArtifacts(rows)
		return qErr
	})
	if err != nil {
		return nil, fmt.Errorf("list recent: %w", err)
	}
	return out, nil
}
