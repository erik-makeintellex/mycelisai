package projects

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	// ErrUnauthorizedChannel is returned when a caller attempts to subscribe a
	// project to an exchange channel outside the caller's verified tenant.
	ErrUnauthorizedChannel = errors.New("exchange channel is not authorized for caller tenant")
	// ErrSubscriptionNotFound is returned when revoking a channel subscription
	// that is not currently active for the project.
	ErrSubscriptionNotFound = errors.New("active project channel subscription not found")
)

// ChannelSubscription records an explicit, revocable link between a Project
// and a tenant-owned Managed Exchange channel.
type ChannelSubscription struct {
	ID               string     `json:"id"`
	TenantID         string     `json:"tenant_id"`
	ProjectID        string     `json:"project_id"`
	ChannelID        string     `json:"channel_id"`
	ChannelName      string     `json:"channel_name"`
	ChannelType      string     `json:"channel_type"`
	Visibility       string     `json:"visibility"`
	SensitivityClass string     `json:"sensitivity_class"`
	Description      string     `json:"description,omitempty"`
	Status           string     `json:"status"`
	SubscribedBy     string     `json:"subscribed_by"`
	RevokedBy        string     `json:"revoked_by,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	RevokedAt        *time.Time `json:"revoked_at,omitempty"`
}

// SubscribeChannelInput configures POST /api/v1/projects/{id}/channels.
type SubscribeChannelInput struct {
	ChannelID string `json:"channel_id"`
}

// ListChannelSubscriptions lists exchange channels subscribed to a tenant-owned
// project. By default only active subscriptions are returned.
func (s *Store) ListChannelSubscriptions(ctx context.Context, tenantID, projectID string, includeRevoked bool) ([]ChannelSubscription, error) {
	trimmedProject := strings.TrimSpace(projectID)
	if _, err := uuid.Parse(trimmedProject); err != nil {
		return nil, fmt.Errorf("%w: project id must be a valid UUID", ErrInvalidInput)
	}
	tx, validatedTenant, err := s.beginTenantTx(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := scanProjectRow(tx.QueryRowContext(ctx, selectProjectCols+` FROM projects WHERE id = $1 AND tenant_id = $2`, trimmedProject, validatedTenant)); err != nil {
		return nil, err
	}

	statusClause := "AND s.status = 'active'"
	if includeRevoked {
		statusClause = ""
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT s.id, s.tenant_id, s.project_id, s.channel_id,
		       c.name, c.type, c.visibility, c.sensitivity_class, COALESCE(c.description, ''),
		       s.status, s.subscribed_by, s.revoked_by, s.created_at, s.revoked_at
		FROM project_channel_subscriptions s
		JOIN exchange_channels c
		  ON c.id = s.channel_id AND c.tenant_id = s.tenant_id
		WHERE s.tenant_id = $1 AND s.project_id = $2 `+statusClause+`
		ORDER BY s.created_at DESC
	`, validatedTenant, trimmedProject)
	if err != nil {
		return nil, fmt.Errorf("projects: list channel subscriptions: %w", err)
	}
	defer rows.Close()

	out := make([]ChannelSubscription, 0)
	for rows.Next() {
		sub, scanErr := scanChannelSubscription(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		out = append(out, *sub)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("projects: commit list channel subscriptions tx: %w", err)
	}
	return out, nil
}

// ActiveChannelIDs returns the server-derived list of active Managed Exchange
// channel IDs authorized for a validated (tenantID, projectID) pair.
func (s *Store) ActiveChannelIDs(ctx context.Context, tenantID, projectID string) ([]string, error) {
	trimmedProject := strings.TrimSpace(projectID)
	if _, err := uuid.Parse(trimmedProject); err != nil {
		return nil, fmt.Errorf("%w: project id must be a valid UUID", ErrInvalidInput)
	}
	tx, validatedTenant, err := s.beginTenantTx(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, `
		SELECT s.channel_id::text
		FROM project_channel_subscriptions s
		JOIN exchange_channels c
		  ON c.id = s.channel_id AND c.tenant_id = s.tenant_id
		WHERE s.tenant_id = $1 AND s.project_id = $2 AND s.status = 'active'
		ORDER BY s.created_at ASC
	`, validatedTenant, trimmedProject)
	if err != nil {
		return nil, fmt.Errorf("projects: active channel ids: %w", err)
	}
	defer rows.Close()

	out := make([]string, 0)
	for rows.Next() {
		var channelID string
		if scanErr := rows.Scan(&channelID); scanErr != nil {
			return nil, fmt.Errorf("projects: scan channel id: %w", scanErr)
		}
		if trimmed := strings.TrimSpace(channelID); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("projects: commit active channel ids tx: %w", err)
	}
	return out, nil
}

// SubscribeChannel creates or reactivates a governed project-to-channel
// subscription after verifying same-tenant ownership of BOTH project and channel.
func (s *Store) SubscribeChannel(ctx context.Context, tenantID, projectID, channelID, subscribedBy string) (*ChannelSubscription, error) {
	trimmedProject := strings.TrimSpace(projectID)
	if _, err := uuid.Parse(trimmedProject); err != nil {
		return nil, fmt.Errorf("%w: project id must be a valid UUID", ErrInvalidInput)
	}
	trimmedChannel := strings.TrimSpace(channelID)
	if _, err := uuid.Parse(trimmedChannel); err != nil {
		return nil, fmt.Errorf("%w: channel_id must be a valid UUID", ErrInvalidInput)
	}

	tx, validatedTenant, err := s.beginTenantTx(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	proj, err := scanProjectRow(tx.QueryRowContext(ctx, selectProjectCols+` FROM projects WHERE id = $1 AND tenant_id = $2`, trimmedProject, validatedTenant))
	if err != nil {
		return nil, err
	}
	if proj.Status == StatusArchived {
		return nil, ErrProjectArchived
	}

	var chName, chType, chVis, chSens, chDesc string
	err = tx.QueryRowContext(ctx, `
		SELECT name, type, visibility, sensitivity_class, COALESCE(description, '')
		FROM exchange_channels
		WHERE id = $1 AND tenant_id = $2
	`, trimmedChannel, validatedTenant).Scan(&chName, &chType, &chVis, &chSens, &chDesc)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUnauthorizedChannel
	}
	if err != nil {
		return nil, fmt.Errorf("projects: verify exchange channel: %w", err)
	}

	now := time.Now().UTC()
	var sub ChannelSubscription
	var revokedAt sql.NullTime
	err = tx.QueryRowContext(ctx, `
		INSERT INTO project_channel_subscriptions (tenant_id, project_id, channel_id, status, subscribed_by, revoked_by, created_at, revoked_at)
		VALUES ($1, $2, $3, 'active', $4, '', $5, NULL)
		ON CONFLICT (tenant_id, project_id, channel_id) DO UPDATE SET
			status = 'active',
			subscribed_by = EXCLUDED.subscribed_by,
			revoked_by = '',
			revoked_at = NULL
		RETURNING id, tenant_id, project_id, channel_id, status, subscribed_by, revoked_by, created_at, revoked_at
	`, validatedTenant, trimmedProject, trimmedChannel, strings.TrimSpace(subscribedBy), now).Scan(
		&sub.ID, &sub.TenantID, &sub.ProjectID, &sub.ChannelID,
		&sub.Status, &sub.SubscribedBy, &sub.RevokedBy, &sub.CreatedAt, &revokedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("projects: upsert channel subscription: %w", err)
	}
	if revokedAt.Valid {
		ts := revokedAt.Time
		sub.RevokedAt = &ts
	}
	sub.ChannelName = chName
	sub.ChannelType = chType
	sub.Visibility = chVis
	sub.SensitivityClass = chSens
	sub.Description = chDesc

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("projects: commit subscribe channel tx: %w", err)
	}
	return &sub, nil
}

// RevokeChannelSubscription revokes an active project-to-channel subscription
// so subsequent shared recall immediately excludes that channel.
func (s *Store) RevokeChannelSubscription(ctx context.Context, tenantID, projectID, channelID, revokedBy string) (*ChannelSubscription, error) {
	trimmedProject := strings.TrimSpace(projectID)
	if _, err := uuid.Parse(trimmedProject); err != nil {
		return nil, fmt.Errorf("%w: project id must be a valid UUID", ErrInvalidInput)
	}
	trimmedChannel := strings.TrimSpace(channelID)
	if _, err := uuid.Parse(trimmedChannel); err != nil {
		return nil, fmt.Errorf("%w: channel id must be a valid UUID", ErrInvalidInput)
	}

	tx, validatedTenant, err := s.beginTenantTx(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := scanProjectRow(tx.QueryRowContext(ctx, selectProjectCols+` FROM projects WHERE id = $1 AND tenant_id = $2`, trimmedProject, validatedTenant)); err != nil {
		return nil, err
	}

	var sub ChannelSubscription
	var revokedAt sql.NullTime
	err = tx.QueryRowContext(ctx, `
		UPDATE project_channel_subscriptions
		SET status = 'revoked', revoked_by = $4, revoked_at = NOW()
		WHERE tenant_id = $1 AND project_id = $2 AND channel_id = $3 AND status = 'active'
		RETURNING id, tenant_id, project_id, channel_id, status, subscribed_by, revoked_by, created_at, revoked_at
	`, validatedTenant, trimmedProject, trimmedChannel, strings.TrimSpace(revokedBy)).Scan(
		&sub.ID, &sub.TenantID, &sub.ProjectID, &sub.ChannelID,
		&sub.Status, &sub.SubscribedBy, &sub.RevokedBy, &sub.CreatedAt, &revokedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrSubscriptionNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("projects: revoke channel subscription: %w", err)
	}
	if revokedAt.Valid {
		ts := revokedAt.Time
		sub.RevokedAt = &ts
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("projects: commit revoke channel tx: %w", err)
	}
	return &sub, nil
}

func scanChannelSubscription(rows *sql.Rows) (*ChannelSubscription, error) {
	var sub ChannelSubscription
	var revokedAt sql.NullTime
	if err := rows.Scan(
		&sub.ID, &sub.TenantID, &sub.ProjectID, &sub.ChannelID,
		&sub.ChannelName, &sub.ChannelType, &sub.Visibility, &sub.SensitivityClass, &sub.Description,
		&sub.Status, &sub.SubscribedBy, &sub.RevokedBy, &sub.CreatedAt, &revokedAt,
	); err != nil {
		return nil, fmt.Errorf("projects: scan channel subscription: %w", err)
	}
	if revokedAt.Valid {
		ts := revokedAt.Time
		sub.RevokedAt = &ts
	}
	return &sub, nil
}
