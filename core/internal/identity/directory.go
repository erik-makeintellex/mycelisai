package identity

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// DirectoryUser is the joined account user and effective active role projection.
type DirectoryUser struct {
	ID              string     `json:"id" db:"id"`
	AccountID       string     `json:"account_id" db:"account_id"`
	Username        string     `json:"username" db:"username"`
	DisplayName     string     `json:"display_name" db:"display_name"`
	Email           string     `json:"email" db:"email"`
	Role            string     `json:"role" db:"role"`
	Status          string     `json:"status" db:"status"`
	ExternalSubject string     `json:"external_subject,omitempty" db:"external_subject"`
	CreatedAt       time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at" db:"updated_at"`
	LastLoginAt     *time.Time `json:"last_login_at,omitempty" db:"last_login_at"`
}

const activeRoleRankSQL = `CASE r.key WHEN 'owner' THEN 4 WHEN 'admin' THEN 3 WHEN 'operator' THEN 2 WHEN 'viewer' THEN 1 ELSE 0 END`

var canonicalSystemRoles = map[string][2]string{
	"owner":    {"Owner", "Full account ownership and access administration"},
	"admin":    {"Admin", "Administrative access across identity and governance"},
	"operator": {"Operator", "Operational execution across organizations and teams"},
	"viewer":   {"Viewer", "Read-only workspace visibility"},
}

func (s *Store) requireAccount(accountID string) (string, error) {
	if s == nil || s.db == nil {
		return "", fmt.Errorf("identity store: database not available")
	}
	if accountID = strings.TrimSpace(accountID); accountID == "" {
		return "", fmt.Errorf("identity store: account_id is required")
	}
	return accountID, nil
}

func (s *Store) requireAccountUser(accountID, userID string) (string, string, error) {
	acct, err := s.requireAccount(accountID)
	if err != nil {
		return "", "", err
	}
	if userID = strings.TrimSpace(userID); userID == "" {
		return "", "", fmt.Errorf("identity store: user_id is required")
	}
	if _, err := uuid.Parse(userID); err != nil {
		return "", "", fmt.Errorf("identity store: invalid user_id %q: %w", userID, err)
	}
	return acct, userID, nil
}

func normalizeSystemRole(roleKey string) (string, [2]string, error) {
	key := strings.ToLower(strings.TrimSpace(roleKey))
	meta, ok := canonicalSystemRoles[key]
	if !ok {
		return "", [2]string{}, fmt.Errorf("identity store: unsupported system role %q", roleKey)
	}
	return key, meta, nil
}

func isValidDirectoryStatus(status string) bool {
	s := strings.ToLower(strings.TrimSpace(status))
	return s == UserStatusActive || s == UserStatusInvited || s == UserStatusDisabled
}

func toDirectoryUser(u *User, role string) *DirectoryUser {
	return &DirectoryUser{
		ID: u.ID, AccountID: u.AccountID, Username: u.Username, DisplayName: u.DisplayName,
		Email: u.Email, Role: role, Status: u.Status, ExternalSubject: u.ExternalSubject,
		CreatedAt: u.CreatedAt, UpdatedAt: u.UpdatedAt, LastLoginAt: u.LastLoginAt,
	}
}

// EnsureDefaultAccount returns the 'default' account, creating it if missing.
func (s *Store) EnsureDefaultAccount(ctx context.Context) (*Account, error) {
	if s == nil || s.db == nil {
		return nil, fmt.Errorf("identity store: database not available")
	}
	row := s.db.QueryRowContext(ctx, `SELECT id, tenant_id, slug, name, status, settings::text, created_at, updated_at FROM accounts WHERE slug = 'default' LIMIT 1`)
	account, err := scanAccount(row)
	if err == nil {
		return account, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("identity store: select default account: %w", err)
	}
	return s.CreateAccount(ctx, Account{TenantID: DefaultTenantID, Slug: "default", Name: "Default Account", Status: AccountStatusActive})
}

// EnsureSystemRole upserts a canonical system role (owner, admin, operator, viewer) and returns its UUID.
func (s *Store) EnsureSystemRole(ctx context.Context, roleKey string) (string, error) {
	if s == nil || s.db == nil {
		return "", fmt.Errorf("identity store: database not available")
	}
	key, meta, err := normalizeSystemRole(roleKey)
	if err != nil {
		return "", err
	}
	var id string
	err = s.db.QueryRowContext(ctx, `INSERT INTO roles (id, account_id, key, name, description, scope) VALUES ($1, NULL, $2, $3, $4, 'system') ON CONFLICT (COALESCE(account_id, '00000000-0000-0000-0000-000000000000'::uuid), key) DO UPDATE SET updated_at = NOW() RETURNING id`,
		uuid.NewString(), key, meta[0], meta[1]).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("identity store: ensure system role %q: %w", key, err)
	}
	return id, nil
}

// ListDirectoryUsers returns non-deleted account users joined with their highest active role.
func (s *Store) ListDirectoryUsers(ctx context.Context, accountID string) ([]DirectoryUser, error) {
	accountID, err := s.requireAccount(accountID)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT u.id, u.account_id, u.username, u.display_name, COALESCE(u.email, ''), COALESCE(ar.role_key, 'viewer') AS role, u.status, COALESCE(u.external_subject, ''), u.created_at, u.updated_at, u.last_login_at FROM users u LEFT JOIN LATERAL (SELECT r.key AS role_key FROM org_memberships m JOIN roles r ON r.id = m.role_id WHERE m.account_id = u.account_id AND m.user_id = u.id AND m.status = 'active' AND (m.expires_at IS NULL OR m.expires_at > NOW()) AND (r.account_id IS NULL OR r.account_id = u.account_id) ORDER BY `+activeRoleRankSQL+` DESC, m.updated_at DESC LIMIT 1) ar ON TRUE WHERE u.account_id = $1 AND u.status <> 'deleted' ORDER BY u.created_at ASC, u.username ASC`, accountID)
	if err != nil {
		return nil, fmt.Errorf("identity store: list directory users: %w", err)
	}
	defer rows.Close()
	users := []DirectoryUser{}
	for rows.Next() {
		var u DirectoryUser
		var lastLogin sql.NullTime
		if err := rows.Scan(&u.ID, &u.AccountID, &u.Username, &u.DisplayName, &u.Email,
			&u.Role, &u.Status, &u.ExternalSubject, &u.CreatedAt, &u.UpdatedAt, &lastLogin); err != nil {
			return nil, fmt.Errorf("identity store: scan directory user: %w", err)
		}
		if lastLogin.Valid {
			u.LastLoginAt = &lastLogin.Time
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

// ListAuditEvents returns recent identity_audit_events ordered by created_at DESC.
func (s *Store) ListAuditEvents(ctx context.Context, accountID string, limit int) ([]AuditEvent, error) {
	accountID, err := s.requireAccount(accountID)
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 50
	} else if limit > 200 {
		limit = 200
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id, account_id, COALESCE(actor_user_id::text, ''), COALESCE(actor_session_id::text, ''), event_type, target_kind, target_id, source_kind, source_channel, payload::text, created_at FROM identity_audit_events WHERE account_id = $1 ORDER BY created_at DESC LIMIT $2`, accountID, limit)
	if err != nil {
		return nil, fmt.Errorf("identity store: list audit events: %w", err)
	}
	defer rows.Close()
	events := []AuditEvent{}
	for rows.Next() {
		ev, err := scanAuditEvent(rows)
		if err != nil {
			return nil, fmt.Errorf("identity store: scan audit event: %w", err)
		}
		events = append(events, *ev)
	}
	return events, rows.Err()
}
