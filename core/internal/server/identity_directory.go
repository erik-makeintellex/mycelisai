package server

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/mycelis/core/internal/identity"
	"github.com/mycelis/core/pkg/protocol"
)

type createIdentityUserRequest struct {
	Name            string `json:"name"`
	DisplayName     string `json:"display_name"`
	Username        string `json:"username"`
	Email           string `json:"email"`
	Role            string `json:"role"`
	Status          string `json:"status"`
	ExternalSubject string `json:"external_subject"`
}

type updateIdentityUserRequest struct {
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	Role        string `json:"role"`
	Status      string `json:"status"`
}

func (s *AdminServer) requireIdentityStore(w http.ResponseWriter) bool {
	if s.Identity == nil || s.DB == nil {
		respondAPIError(w, "Identity directory store not available", http.StatusServiceUnavailable)
		return false
	}
	return true
}

func (s *AdminServer) resolveDefaultIdentityAccount(w http.ResponseWriter, r *http.Request, op string) (*identity.Account, bool) {
	account, err := s.Identity.EnsureDefaultAccount(r.Context())
	if err != nil {
		log.Printf("%s: ensure default account: %v", op, err)
		respondAPIError(w, "Failed to resolve identity account", http.StatusInternalServerError)
		return nil, false
	}
	return account, true
}

func callerUserIDFromRequest(r *http.Request) string {
	if caller := IdentityFromContext(r.Context()); caller != nil {
		return strings.TrimSpace(caller.UserID)
	}
	return ""
}

func parseDirectoryUserID(w http.ResponseWriter, r *http.Request) (string, bool) {
	userID := strings.TrimSpace(r.PathValue("id"))
	if userID == "" {
		respondAPIError(w, "user id is required", http.StatusBadRequest)
		return "", false
	}
	if _, err := uuid.Parse(userID); err != nil {
		respondAPIError(w, "user id must be a valid UUID", http.StatusBadRequest)
		return "", false
	}
	return userID, true
}

func firstTrimmed(a, b string) string {
	if v := strings.TrimSpace(a); v != "" {
		return v
	}
	return strings.TrimSpace(b)
}

func isValidDirectoryRole(role string) bool {
	return role == "owner" || role == "admin" || role == "operator" || role == "viewer"
}

func isValidEmailAddress(email string) bool {
	if email == "" || strings.ContainsAny(email, " \t\r\n") {
		return false
	}
	at := strings.IndexByte(email, '@')
	return at > 0 && at < len(email)-1 && strings.IndexByte(email[at+1:], '@') == -1
}

func deriveDirectoryUsername(rawUsername, email, displayName string) string {
	seed := strings.TrimSpace(rawUsername)
	if seed == "" {
		if at := strings.IndexByte(email, '@'); at > 0 {
			seed = email[:at]
		} else {
			seed = displayName
		}
	}
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(seed)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-' {
			b.WriteRune(r)
		} else if r == ' ' {
			b.WriteByte('.')
		}
	}
	if cleaned := strings.Trim(b.String(), "._-"); cleaned != "" {
		return cleaned
	}
	return "user"
}

func isDuplicateIdentityErr(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(strings.ToLower(err.Error()), "duplicate key") || strings.Contains(strings.ToLower(err.Error()), "unique constraint")
}

func respondDirectoryNotFoundOrError(w http.ResponseWriter, op, userID, fallbackMsg string, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		respondAPIError(w, "User not found", http.StatusNotFound)
		return
	}
	log.Printf("%s: user %s: %v", op, userID, err)
	respondAPIError(w, fallbackMsg, http.StatusInternalServerError)
}

// HandleListIdentityUsers returns the persisted enterprise directory for the default account.
// GET /api/v1/identity/users
func (s *AdminServer) HandleListIdentityUsers(w http.ResponseWriter, r *http.Request) {
	if !s.requireIdentityStore(w) {
		return
	}
	account, ok := s.resolveDefaultIdentityAccount(w, r, "HandleListIdentityUsers")
	if !ok {
		return
	}
	users, err := s.Identity.ListDirectoryUsers(r.Context(), account.ID)
	if err != nil {
		log.Printf("HandleListIdentityUsers: list users: %v", err)
		respondAPIError(w, "Failed to list identity directory users", http.StatusInternalServerError)
		return
	}
	respondAPIJSON(w, http.StatusOK, protocol.NewAPISuccess(map[string]any{
		"account_id": account.ID, "persistence": "database", "users": users,
	}))
}

// HandleCreateIdentityUser creates or invites a directory user with an audited role assignment.
// POST /api/v1/identity/users
func (s *AdminServer) HandleCreateIdentityUser(w http.ResponseWriter, r *http.Request) {
	if !requireAdminIfAuthenticated(w, r, "identity:manage_users") || !s.requireIdentityStore(w) {
		return
	}
	var req createIdentityUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondAPIError(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}
	displayName := firstTrimmed(req.DisplayName, req.Name)
	if displayName == "" {
		respondAPIError(w, "name or display_name is required", http.StatusBadRequest)
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if !isValidEmailAddress(email) {
		respondAPIError(w, "valid email address is required", http.StatusBadRequest)
		return
	}
	role := firstTrimmed(strings.ToLower(req.Role), "viewer")
	if !isValidDirectoryRole(role) {
		respondAPIError(w, "role must be one of owner, admin, operator, viewer", http.StatusBadRequest)
		return
	}
	status := firstTrimmed(strings.ToLower(req.Status), identity.UserStatusInvited)
	if status != identity.UserStatusActive && status != identity.UserStatusInvited {
		respondAPIError(w, "status must be active or invited", http.StatusBadRequest)
		return
	}
	account, ok := s.resolveDefaultIdentityAccount(w, r, "HandleCreateIdentityUser")
	if !ok {
		return
	}
	created, err := s.Identity.UpsertDirectoryUser(r.Context(), account.ID, identity.User{
		Username: deriveDirectoryUsername(req.Username, email, displayName), DisplayName: displayName,
		Email: email, Status: status, ExternalSubject: strings.TrimSpace(req.ExternalSubject),
	}, role, callerUserIDFromRequest(r))
	if err != nil {
		if isDuplicateIdentityErr(err) {
			respondAPIError(w, "User with that email or username already exists", http.StatusConflict)
			return
		}
		log.Printf("HandleCreateIdentityUser: upsert user: %v", err)
		respondAPIError(w, "Failed to create directory user", http.StatusInternalServerError)
		return
	}
	respondAPIJSON(w, http.StatusCreated, protocol.NewAPISuccess(created))
}

// HandleUpdateIdentityUser updates a user's display name, status, or active role.
// PATCH /api/v1/identity/users/{id}
func (s *AdminServer) HandleUpdateIdentityUser(w http.ResponseWriter, r *http.Request) {
	if !requireAdminIfAuthenticated(w, r, "identity:manage_users") || !s.requireIdentityStore(w) {
		return
	}
	userID, ok := parseDirectoryUserID(w, r)
	if !ok {
		return
	}
	var req updateIdentityUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondAPIError(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}
	displayName := firstTrimmed(req.DisplayName, req.Name)
	role := strings.ToLower(strings.TrimSpace(req.Role))
	if role != "" && !isValidDirectoryRole(role) {
		respondAPIError(w, "role must be one of owner, admin, operator, viewer", http.StatusBadRequest)
		return
	}
	status := strings.ToLower(strings.TrimSpace(req.Status))
	if status != "" && status != identity.UserStatusActive && status != identity.UserStatusInvited && status != identity.UserStatusDisabled {
		respondAPIError(w, "status must be one of active, invited, disabled", http.StatusBadRequest)
		return
	}
	if displayName == "" && role == "" && status == "" {
		respondAPIError(w, "at least one field (name, display_name, role, or status) is required", http.StatusBadRequest)
		return
	}
	account, ok := s.resolveDefaultIdentityAccount(w, r, "HandleUpdateIdentityUser")
	if !ok {
		return
	}
	updated, err := s.Identity.UpdateDirectoryUser(r.Context(), account.ID, userID, displayName, status, role, callerUserIDFromRequest(r))
	if err != nil {
		respondDirectoryNotFoundOrError(w, "HandleUpdateIdentityUser", userID, "Failed to update directory user", err)
		return
	}
	respondAPIJSON(w, http.StatusOK, protocol.NewAPISuccess(updated))
}

// HandleDeleteIdentityUser soft-deletes a directory user and revokes active memberships.
// DELETE /api/v1/identity/users/{id}
func (s *AdminServer) HandleDeleteIdentityUser(w http.ResponseWriter, r *http.Request) {
	if !requireAdminIfAuthenticated(w, r, "identity:manage_users") || !s.requireIdentityStore(w) {
		return
	}
	userID, ok := parseDirectoryUserID(w, r)
	if !ok {
		return
	}
	actorID := callerUserIDFromRequest(r)
	if actorID != "" && strings.EqualFold(actorID, userID) {
		respondAPIError(w, "Cannot delete your own active account", http.StatusBadRequest)
		return
	}
	account, ok := s.resolveDefaultIdentityAccount(w, r, "HandleDeleteIdentityUser")
	if !ok {
		return
	}
	if err := s.Identity.DeleteDirectoryUser(r.Context(), account.ID, userID, actorID); err != nil {
		respondDirectoryNotFoundOrError(w, "HandleDeleteIdentityUser", userID, "Failed to delete directory user", err)
		return
	}
	respondAPIJSON(w, http.StatusOK, protocol.NewAPISuccess(map[string]any{"id": userID, "status": identity.UserStatusDeleted}))
}

// HandleListIdentityAudit returns recent audited identity directory events.
// GET /api/v1/identity/audit
func (s *AdminServer) HandleListIdentityAudit(w http.ResponseWriter, r *http.Request) {
	if !requireAdminIfAuthenticated(w, r, "identity:audit") || !s.requireIdentityStore(w) {
		return
	}
	limit := 50
	if rawLimit := strings.TrimSpace(r.URL.Query().Get("limit")); rawLimit != "" {
		parsed, err := strconv.Atoi(rawLimit)
		if err != nil || parsed <= 0 {
			respondAPIError(w, "limit must be a positive integer", http.StatusBadRequest)
			return
		}
		limit = parsed
	}
	account, ok := s.resolveDefaultIdentityAccount(w, r, "HandleListIdentityAudit")
	if !ok {
		return
	}
	events, err := s.Identity.ListAuditEvents(r.Context(), account.ID, limit)
	if err != nil {
		log.Printf("HandleListIdentityAudit: list audit events: %v", err)
		respondAPIError(w, "Failed to list identity audit events", http.StatusInternalServerError)
		return
	}
	respondAPIJSON(w, http.StatusOK, protocol.NewAPISuccess(map[string]any{"account_id": account.ID, "events": events}))
}
