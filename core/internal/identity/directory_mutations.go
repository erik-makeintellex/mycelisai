package identity

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

// UpsertDirectoryUser creates or updates a user, assigns the canonical role, and writes an audit event in one transaction.
func (s *Store) UpsertDirectoryUser(ctx context.Context, accountID string, user User, roleKey string, actorUserID string) (*DirectoryUser, error) {
	accountID, err := s.requireAccount(accountID)
	if err != nil {
		return nil, err
	}
	canonicalRole, _, err := normalizeSystemRole(defaultString(roleKey, "viewer"))
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(user.Status) != "" && !isValidDirectoryStatus(user.Status) {
		return nil, fmt.Errorf("identity store: invalid user status %q", user.Status)
	}
	user.AccountID = accountID
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("identity store: begin upsert directory user: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	created, err := insertUserTx(ctx, tx, user)
	if err != nil {
		return nil, err
	}
	roleID, err := ensureSystemRoleTx(ctx, tx, canonicalRole)
	if err != nil {
		return nil, err
	}
	if _, err := assignRoleTx(ctx, tx, OrgMembership{AccountID: accountID, UserID: created.ID, RoleID: roleID, Status: UserStatusActive}); err != nil {
		return nil, fmt.Errorf("identity store: assign directory role: %w", err)
	}
	payload := map[string]any{"username": created.Username, "display_name": created.DisplayName, "email": created.Email, "role": canonicalRole, "status": created.Status}
	if err := recordDirectoryAuditTx(ctx, tx, accountID, actorUserID, "user.upserted", created.ID, payload); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("identity store: commit upsert directory user: %w", err)
	}
	return toDirectoryUser(created, canonicalRole), nil
}

// UpdateDirectoryUser updates a user's display name/status, optionally rotates active role, and writes an audit event in one transaction.
func (s *Store) UpdateDirectoryUser(ctx context.Context, accountID, userID string, displayName, status, roleKey string, actorUserID string) (*DirectoryUser, error) {
	accountID, userID, err := s.requireAccountUser(accountID, userID)
	if err != nil {
		return nil, err
	}
	displayName, status, roleKey = strings.TrimSpace(displayName), strings.ToLower(strings.TrimSpace(status)), strings.ToLower(strings.TrimSpace(roleKey))
	if status != "" && !isValidDirectoryStatus(status) {
		return nil, fmt.Errorf("identity store: invalid user status %q", status)
	}
	if roleKey != "" {
		if roleKey, _, err = normalizeSystemRole(roleKey); err != nil {
			return nil, err
		}
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("identity store: begin update directory user: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	row := tx.QueryRowContext(ctx, `UPDATE users SET display_name = COALESCE(NULLIF($3, ''), display_name), status = COALESCE(NULLIF($4, ''), status), updated_at = NOW() WHERE account_id = $1 AND id = $2 AND status <> 'deleted' RETURNING id, account_id, username, COALESCE(email, ''), display_name, status, COALESCE(external_subject, ''), created_at, updated_at, last_login_at`,
		accountID, userID, displayName, status)
	updated, err := scanUser(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, sql.ErrNoRows
		}
		return nil, fmt.Errorf("identity store: update directory user: %w", err)
	}
	resolvedRole, err := syncDirectoryRoleTx(ctx, tx, accountID, userID, roleKey)
	if err != nil {
		return nil, err
	}
	payload := map[string]any{"display_name": updated.DisplayName, "status": updated.Status, "role": resolvedRole}
	if err := recordDirectoryAuditTx(ctx, tx, accountID, actorUserID, "user.updated", updated.ID, payload); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("identity store: commit update directory user: %w", err)
	}
	return toDirectoryUser(updated, resolvedRole), nil
}

// DeleteDirectoryUser soft-deletes a user, disables active memberships, and records an audit event in one transaction.
func (s *Store) DeleteDirectoryUser(ctx context.Context, accountID, userID, actorUserID string) error {
	accountID, userID, err := s.requireAccountUser(accountID, userID)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("identity store: begin delete directory user: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx, `UPDATE users SET status = 'deleted', updated_at = NOW() WHERE account_id = $1 AND id = $2 AND status <> 'deleted'`, accountID, userID)
	if err != nil {
		return fmt.Errorf("identity store: delete directory user: %w", err)
	}
	if affected, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("identity store: delete directory user rows affected: %w", err)
	} else if affected == 0 {
		return sql.ErrNoRows
	}
	if _, err := tx.ExecContext(ctx, `UPDATE org_memberships SET status = 'disabled', updated_at = NOW() WHERE account_id = $1 AND user_id = $2 AND status = 'active'`, accountID, userID); err != nil {
		return fmt.Errorf("identity store: disable deleted user memberships: %w", err)
	}
	if err := recordDirectoryAuditTx(ctx, tx, accountID, actorUserID, "user.deleted", userID, map[string]any{"status": UserStatusDeleted}); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("identity store: commit delete directory user: %w", err)
	}
	return nil
}

func insertUserTx(ctx context.Context, tx *sql.Tx, user User) (*User, error) {
	user = normalizeUser(user)
	row := tx.QueryRowContext(ctx, `
		INSERT INTO users (id, account_id, username, email, display_name, status, external_subject)
		VALUES ($1, $2, $3, NULLIF($4, ''), $5, $6, NULLIF($7, ''))
		ON CONFLICT (id) DO UPDATE
		SET account_id = EXCLUDED.account_id, username = EXCLUDED.username, email = EXCLUDED.email,
			display_name = EXCLUDED.display_name, status = EXCLUDED.status,
			external_subject = EXCLUDED.external_subject, updated_at = NOW()
		RETURNING id, account_id, username, COALESCE(email, ''), display_name, status,
			COALESCE(external_subject, ''), created_at, updated_at, last_login_at
	`, user.ID, user.AccountID, user.Username, user.Email, user.DisplayName, user.Status, user.ExternalSubject)
	return scanUser(row)
}

func ensureSystemRoleTx(ctx context.Context, tx *sql.Tx, roleKey string) (string, error) {
	key, meta, err := normalizeSystemRole(roleKey)
	if err != nil {
		return "", err
	}
	var id string
	err = tx.QueryRowContext(ctx, `INSERT INTO roles (id, account_id, key, name, description, scope) VALUES ($1, NULL, $2, $3, $4, 'system') ON CONFLICT (COALESCE(account_id, '00000000-0000-0000-0000-000000000000'::uuid), key) DO UPDATE SET updated_at = NOW() RETURNING id`,
		uuid.NewString(), key, meta[0], meta[1]).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("identity store: ensure system role %q: %w", key, err)
	}
	return id, nil
}

func assignRoleTx(ctx context.Context, tx *sql.Tx, membership OrgMembership) (*OrgMembership, error) {
	membership = normalizeMembership(membership)
	row := tx.QueryRowContext(ctx, `
		WITH valid_role AS (SELECT id FROM roles WHERE id = $5 AND (account_id IS NULL OR account_id = $2))
		INSERT INTO org_memberships (id, account_id, user_id, group_id, role_id, status, expires_at)
		SELECT $1, $2, $3, NULLIF($4, '')::uuid, id, $6, $7 FROM valid_role
		ON CONFLICT (account_id, user_id, role_id, COALESCE(group_id, '00000000-0000-0000-0000-000000000000'::uuid))
		DO UPDATE SET status = EXCLUDED.status, expires_at = EXCLUDED.expires_at, updated_at = NOW()
		RETURNING id, account_id, user_id, COALESCE(group_id::text, ''), role_id, status, created_at, updated_at, expires_at
	`, membership.ID, membership.AccountID, membership.UserID, membership.GroupID, membership.RoleID, membership.Status, membership.ExpiresAt)
	return scanMembership(row)
}

func syncDirectoryRoleTx(ctx context.Context, tx *sql.Tx, accountID, userID, roleKey string) (string, error) {
	if roleKey == "" {
		var activeRole string
		err := tx.QueryRowContext(ctx, `SELECT COALESCE((SELECT r.key FROM org_memberships m JOIN roles r ON r.id = m.role_id WHERE m.account_id = $1 AND m.user_id = $2 AND m.status = 'active' AND (m.expires_at IS NULL OR m.expires_at > NOW()) AND (r.account_id IS NULL OR r.account_id = m.account_id) ORDER BY `+activeRoleRankSQL+` DESC, m.updated_at DESC LIMIT 1), 'viewer')`, accountID, userID).Scan(&activeRole)
		if err != nil {
			return "", fmt.Errorf("identity store: lookup active role: %w", err)
		}
		return activeRole, nil
	}
	roleID, err := ensureSystemRoleTx(ctx, tx, roleKey)
	if err != nil {
		return "", err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE org_memberships SET status = 'disabled', updated_at = NOW() WHERE account_id = $1 AND user_id = $2 AND status = 'active' AND role_id <> $3`, accountID, userID, roleID); err != nil {
		return "", fmt.Errorf("identity store: disable prior memberships: %w", err)
	}
	if _, err := assignRoleTx(ctx, tx, OrgMembership{AccountID: accountID, UserID: userID, RoleID: roleID, Status: UserStatusActive}); err != nil {
		return "", fmt.Errorf("identity store: assign updated role: %w", err)
	}
	return roleKey, nil
}

func recordDirectoryAuditTx(ctx context.Context, tx *sql.Tx, accountID, actorUserID, eventType, targetID string, payload map[string]any) error {
	if payload == nil {
		payload = map[string]any{}
	}
	actor, actorUUID := strings.TrimSpace(actorUserID), ""
	if actor != "" {
		payload["actor"] = actor
		if _, err := uuid.Parse(actor); err == nil {
			actorUUID = actor
		}
	}
	payloadJSON, err := marshalMap(payload)
	if err != nil {
		return fmt.Errorf("identity store: marshal %s audit payload: %w", eventType, err)
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO identity_audit_events (id, account_id, actor_user_id, actor_session_id, event_type, target_kind, target_id, source_kind, source_channel, payload) VALUES ($1, $2, (SELECT id FROM users WHERE id = NULLIF($3, '')::uuid), NULL, $4, $5, $6, $7, $8, $9::jsonb)`,
		uuid.NewString(), accountID, actorUUID, eventType, "user", targetID, "web_api", "identity.directory", payloadJSON)
	if err != nil {
		return fmt.Errorf("identity store: record %s audit: %w", eventType, err)
	}
	return nil
}
