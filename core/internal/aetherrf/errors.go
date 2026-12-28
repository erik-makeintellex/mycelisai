package aetherrf

import (
	"errors"
	"fmt"
)

// Problem mirrors AetherRF's RFC-7807-style error payload (api/schemas/common.yaml).
// Client branching MUST inspect Status, Code, and Reason — never Detail.
type Problem struct {
	Type         string `json:"type"`
	Title        string `json:"title"`
	Status       int    `json:"status"`
	Code         string `json:"code"`
	Detail       string `json:"detail,omitempty"`
	Reason       string `json:"reason,omitempty"`
	OldestCursor string `json:"oldest_cursor,omitempty"`
	MissedEvents int    `json:"missed_events,omitempty"`
}

// Sentinel errors for callers using errors.Is.
var (
	ErrNotConfigured       = errors.New("aetherrf: station connector not configured")
	ErrUnauthenticated     = errors.New("aetherrf: access ended or invalid credential")
	ErrForbidden           = errors.New("aetherrf: action forbidden for credential or grant")
	ErrNotFound            = errors.New("aetherrf: resource not found")
	ErrIdempotencyConflict = errors.New("aetherrf: idempotency key reused for a different request")
	ErrInvalidState        = errors.New("aetherrf: invalid station or discussion state")
	ErrCursorExpired       = errors.New("aetherrf: event cursor expired")
	ErrDeclined            = errors.New("aetherrf: scan request declined")
	ErrBudgetExhausted     = errors.New("aetherrf: grant scan budget exhausted")
	ErrTransient           = errors.New("aetherrf: station unreachable or temporarily unavailable")
	ErrBadRequest          = errors.New("aetherrf: invalid request parameter")
	ErrOperateApproval     = errors.New("aetherrf: operate mode requires explicit approval")
)

// APIError wraps a structured AetherRF Problem together with a typed sentinel
// error matching the contract retry/refusal table.
type APIError struct {
	Kind    error
	Status  int
	Code    string
	Reason  string
	Title   string
	Detail  string
	Problem *Problem
}

func (e *APIError) Error() string {
	if e == nil {
		return ""
	}
	if e.Reason != "" {
		return fmt.Sprintf("aetherrf HTTP %d (%s/%s): %s", e.Status, e.Code, e.Reason, safeTitle(e))
	}
	if e.Code != "" {
		return fmt.Sprintf("aetherrf HTTP %d (%s): %s", e.Status, e.Code, safeTitle(e))
	}
	return fmt.Sprintf("aetherrf HTTP %d: %s", e.Status, safeTitle(e))
}

func (e *APIError) Unwrap() error { return e.Kind }

func safeTitle(e *APIError) string {
	if e.Title != "" {
		return e.Title
	}
	if e.Kind != nil {
		return e.Kind.Error()
	}
	return "request failed"
}

// Retryable reports whether repeating the exact same request with the exact
// same Idempotency-Key is safe according to the AetherRF contract.
func (e *APIError) Retryable() bool {
	if e == nil {
		return false
	}
	return errors.Is(e.Kind, ErrTransient)
}

// IsEmergencyStop reports whether the station owner is holding the receiver.
func (e *APIError) IsEmergencyStop() bool {
	return e != nil && errors.Is(e.Kind, ErrDeclined) && e.Reason == "emergency_stop"
}

// CursorExpiredError carries resume metadata from HTTP 410 cursor_expired.
type CursorExpiredError struct {
	APIError
	OldestCursor string
	MissedEvents int
}

func (e *CursorExpiredError) Unwrap() error { return ErrCursorExpired }

// InvalidStateError exposes discussion/station 409 invalid_state reasons.
type InvalidStateError struct {
	APIError
}

func (e *InvalidStateError) Unwrap() error { return ErrInvalidState }
func (e *InvalidStateError) IsModelBusy() bool {
	return e != nil && e.Reason == "model_busy"
}
func (e *InvalidStateError) IsNoModel() bool {
	return e != nil && e.Reason == "no_model"
}
func (e *InvalidStateError) IsDiscussionFull() bool {
	return e != nil && e.Reason == "discussion_full"
}
func (e *InvalidStateError) IsStillAnswering() bool {
	return e != nil && e.Reason == "still_answering"
}

// DeclinedError wraps HTTP 422 declined with its structured reason.
type DeclinedError struct {
	APIError
}

func (e *DeclinedError) Unwrap() error { return ErrDeclined }

// TransientError wraps network failures (no reply) and HTTP 503 shutting_down.
type TransientError struct {
	APIError
	Cause error
}

func (e *TransientError) Unwrap() error { return ErrTransient }

func (e *TransientError) Error() string {
	if e.Status == 503 {
		return e.APIError.Error()
	}
	if e.Cause != nil {
		return fmt.Sprintf("aetherrf station unreachable: %v", e.Cause)
	}
	return ErrTransient.Error()
}

// classifyProblem maps an HTTP status and Problem payload strictly using
// status, code, and reason — never detail.
func classifyProblem(status int, prob Problem) error {
	base := APIError{
		Status:  status,
		Code:    prob.Code,
		Reason:  prob.Reason,
		Title:   prob.Title,
		Detail:  prob.Detail,
		Problem: &prob,
	}
	switch status {
	case 400:
		base.Kind = ErrBadRequest
		return &base
	case 401:
		base.Kind = ErrUnauthenticated
		return &base
	case 403:
		base.Kind = ErrForbidden
		return &base
	case 404:
		base.Kind = ErrNotFound
		return &base
	case 409:
		if prob.Code == "idempotency_conflict" {
			base.Kind = ErrIdempotencyConflict
			return &base
		}
		base.Kind = ErrInvalidState
		return &InvalidStateError{APIError: base}
	case 410:
		if prob.Code == "cursor_expired" || prob.Code == "cursor_unknown_journal" {
			base.Kind = ErrCursorExpired
			return &CursorExpiredError{
				APIError:     base,
				OldestCursor: prob.OldestCursor,
				MissedEvents: prob.MissedEvents,
			}
		}
		base.Kind = ErrNotFound
		return &base
	case 422:
		base.Kind = ErrDeclined
		return &DeclinedError{APIError: base}
	case 429:
		base.Kind = ErrBudgetExhausted
		return &base
	case 503:
		base.Kind = ErrTransient
		return &TransientError{APIError: base}
	default:
		if status >= 500 {
			base.Kind = ErrTransient
			return &TransientError{APIError: base}
		}
		base.Kind = ErrBadRequest
		return &base
	}
}
