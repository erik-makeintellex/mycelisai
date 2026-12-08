from __future__ import annotations

from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def test_admin_server_wires_identity_store():
    admin_text = (ROOT / "core/internal/server/admin.go").read_text(encoding="utf-8")

    assert '"github.com/mycelis/core/internal/identity"' in admin_text
    assert "Identity" in admin_text and "*identity.Store" in admin_text
    assert "identity.NewStore(db)" in admin_text


def test_admin_routes_registers_enterprise_identity_endpoints():
    routes_text = (ROOT / "core/internal/server/admin_routes.go").read_text(encoding="utf-8")

    for route in (
        'mux.HandleFunc("GET /api/v1/identity/users", s.HandleListIdentityUsers)',
        'mux.HandleFunc("POST /api/v1/identity/users", s.HandleCreateIdentityUser)',
        'mux.HandleFunc("PATCH /api/v1/identity/users/{id}", s.HandleUpdateIdentityUser)',
        'mux.HandleFunc("DELETE /api/v1/identity/users/{id}", s.HandleDeleteIdentityUser)',
        'mux.HandleFunc("GET /api/v1/identity/audit", s.HandleListIdentityAudit)',
    ):
        assert route in routes_text, f"Missing route registration: {route}"


def test_identity_directory_handlers_enforce_rbac_and_fail_closed():
    handler_text = (ROOT / "core/internal/server/identity_directory.go").read_text(encoding="utf-8")
    store_text = (
        (ROOT / "core/internal/identity/directory.go").read_text(encoding="utf-8")
        + "\n"
        + (ROOT / "core/internal/identity/directory_mutations.go").read_text(encoding="utf-8")
    )

    assert 'requireAdminIfAuthenticated(w, r, "identity:manage_users")' in handler_text
    assert 'requireAdminIfAuthenticated(w, r, "identity:audit")' in handler_text
    assert "http.StatusServiceUnavailable" in handler_text
    assert "s.Identity == nil || s.DB == nil" in handler_text
    assert "sql.ErrNoRows" in handler_text
    assert "Cannot delete your own active account" in handler_text
    assert "uuid.Parse(" in handler_text
    assert "BeginTx(" in store_text
    assert "tx.Commit()" in store_text
    assert "SELECT id FROM users WHERE id = NULLIF($3, '')::uuid" in store_text

    for method in (
        "func (s *Store) EnsureDefaultAccount(",
        "func (s *Store) EnsureSystemRole(",
        "func (s *Store) ListDirectoryUsers(",
        "func (s *Store) UpsertDirectoryUser(",
        "func (s *Store) UpdateDirectoryUser(",
        "func (s *Store) DeleteDirectoryUser(",
        "func (s *Store) ListAuditEvents(",
    ):
        assert method in store_text, f"Missing identity store directory method: {method}"

    for audit_type in ('"user.upserted"', '"user.updated"', '"user.deleted"'):
        assert audit_type in store_text, f"Missing identity audit event type: {audit_type}"


def test_users_page_wires_enterprise_identity_api():
    users_page = ROOT / "interface/components/settings/UsersPage.tsx"
    text = users_page.read_text(encoding="utf-8")

    assert "/api/v1/identity/users" in text
