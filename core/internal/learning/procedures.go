package learning

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

var (
	// ErrProcedureNotFound is returned when a procedure ID does not exist for the org.
	ErrProcedureNotFound = errors.New("learning: procedure proposal not found")
	// ErrProcedureRejected is returned when attempting to promote a rejected proposal.
	ErrProcedureRejected = errors.New("learning: rejected procedure cannot be promoted")
)

// ProcedureStore maintains review-gated candidate and promoted specialist procedures
// per organization. Procedures never auto-promote without explicit operator action.
type ProcedureStore struct {
	mu    sync.RWMutex
	byOrg map[string][]ProcedureProposal
	now   func() time.Time
}

// NewProcedureStore constructs an empty in-memory review-gated procedure store.
func NewProcedureStore() *ProcedureStore {
	return &ProcedureStore{
		byOrg: make(map[string][]ProcedureProposal),
		now:   func() time.Time { return time.Now().UTC() },
	}
}

// RecordCandidate stores a review-gated procedure candidate, deduplicating by
// (specialist_role, name) while never overriding an already rejected or promoted entry.
func (s *ProcedureStore) RecordCandidate(orgID string, proc ProcedureProposal) ProcedureProposal {
	s.mu.Lock()
	defer s.mu.Unlock()

	proc.OrganizationID = orgID
	proc.ReviewRequired = true
	proc.Status = ProcedureCandidate
	if proc.CreatedAt == "" {
		proc.CreatedAt = s.now().UTC().Format(time.RFC3339)
	}

	existing := s.byOrg[orgID]
	for idx, cur := range existing {
		if strings.EqualFold(cur.SpecialistRole, proc.SpecialistRole) && strings.EqualFold(cur.Name, proc.Name) {
			if cur.Status == ProcedureRejected || cur.Status == ProcedurePromoted {
				return cur
			}
			cur.EvidenceRunIDs = mergeUniqueStrings(cur.EvidenceRunIDs, proc.EvidenceRunIDs)
			if proc.Confidence > cur.Confidence {
				cur.Confidence = proc.Confidence
			}
			cur.Summary = proc.Summary
			existing[idx] = cur
			s.byOrg[orgID] = existing
			return cur
		}
	}

	s.byOrg[orgID] = append([]ProcedureProposal{proc}, existing...)
	return proc
}

// List returns candidate and promoted procedures for orgID, optionally filtered by specialistRole.
func (s *ProcedureStore) List(orgID string, specialistRole string) []ProcedureProposal {
	s.mu.RLock()
	defer s.mu.RUnlock()

	roleFilter := strings.TrimSpace(specialistRole)
	items := s.byOrg[orgID]
	out := make([]ProcedureProposal, 0, len(items))
	for _, item := range items {
		if roleFilter != "" && !strings.EqualFold(item.SpecialistRole, roleFilter) {
			continue
		}
		out = append(out, item)
	}
	return out
}

// Promote transitions a review-gated candidate procedure into ProcedurePromoted
// with explicit actor attribution. Rejected proposals fail closed.
func (s *ProcedureStore) Promote(orgID, procID, actor string) (ProcedureProposal, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	actor = strings.TrimSpace(actor)
	if actor == "" {
		return ProcedureProposal{}, fmt.Errorf("learning: promotion requires an authenticated actor")
	}

	items := s.byOrg[orgID]
	for idx, item := range items {
		if item.ID != procID {
			continue
		}
		if item.Status == ProcedureRejected {
			return ProcedureProposal{}, ErrProcedureRejected
		}
		item.Status = ProcedurePromoted
		item.ReviewRequired = false
		item.PromotedBy = actor
		item.PromotedAt = s.now().UTC().Format(time.RFC3339)
		items[idx] = item
		s.byOrg[orgID] = items
		return item, nil
	}
	return ProcedureProposal{}, ErrProcedureNotFound
}

// Reject marks a procedure proposal as rejected so future loops do not silently re-activate it.
func (s *ProcedureStore) Reject(orgID, procID, reason string) (ProcedureProposal, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	items := s.byOrg[orgID]
	for idx, item := range items {
		if item.ID != procID {
			continue
		}
		item.Status = ProcedureRejected
		item.ReviewRequired = false
		item.RejectedReason = strings.TrimSpace(reason)
		items[idx] = item
		s.byOrg[orgID] = items
		return item, nil
	}
	return ProcedureProposal{}, ErrProcedureNotFound
}

func mergeUniqueStrings(a, b []string) []string {
	seen := make(map[string]bool, len(a)+len(b))
	out := make([]string, 0, len(a)+len(b))
	for _, list := range [][]string{a, b} {
		for _, v := range list {
			v = strings.TrimSpace(v)
			if v == "" || seen[v] {
				continue
			}
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}
