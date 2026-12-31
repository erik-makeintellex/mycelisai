package aetherrf

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// ListDiscussions returns the broker's discussions (newest updated first).
// Used for lost-reply recovery when a station predates [NEXT] Idempotency-Key support.
func (c *Client) ListDiscussions(ctx context.Context, observationID string, limit int) ([]DiscussionSummary, error) {
	q := url.Values{}
	if observationID != "" {
		q.Set("observation_id", observationID)
	}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	path := "/v1/discussions"
	if enc := q.Encode(); enc != "" {
		path += "?" + enc
	}
	var wrap struct {
		Discussions []DiscussionSummary `json:"discussions"`
	}
	_, err := c.doJSON(ctx, http.MethodGet, path, c.cfg.Secret, "", nil, &wrap)
	return wrap.Discussions, err
}

// StartDiscussion starts a question with the station's own model using the broker secret.
// Handles [NEXT] lost-reply recovery: if a transient error happens before receiving a reply,
// checks ListDiscussions for an existing matching question before retrying.
func (c *Client) StartDiscussion(ctx context.Context, idemKey string, req DiscussionRequest) (Discussion, error) {
	var out Discussion
	_, err := c.doIdempotentJSON(ctx, http.MethodPost, "/v1/discussions", c.cfg.Secret, "start_discussion", idemKey, req, &out)
	if err != nil {
		var transient *TransientError
		if errors.As(err, &transient) {
			if recovered, ok := c.recoverLostDiscussion(ctx, req); ok {
				_ = c.store.CompleteIdempotencyKey(ctx, idemKey, recovered.ID, "recovered")
				return recovered, nil
			}
		}
		return Discussion{}, err
	}
	_ = c.store.CompleteIdempotencyKey(ctx, idemKey, out.ID, "completed")
	return out, nil
}

// AskFollowUp asks another question inside an existing discussion (max 20 turns).
func (c *Client) AskFollowUp(ctx context.Context, discussionID, idemKey string, req QuestionRequest) (Discussion, error) {
	var out Discussion
	path := "/v1/discussions/" + url.PathEscape(discussionID) + "/questions"
	_, err := c.doIdempotentJSON(ctx, http.MethodPost, path, c.cfg.Secret, "ask_followup", idemKey, req, &out)
	if err != nil {
		return Discussion{}, err
	}
	_ = c.store.CompleteIdempotencyKey(ctx, idemKey, out.ID, "completed")
	return out, nil
}

// GetDiscussion reads a discussion, optionally long-polling via wait_seconds (0..20).
func (c *Client) GetDiscussion(ctx context.Context, discussionID string, waitSeconds int) (Discussion, error) {
	path := "/v1/discussions/" + url.PathEscape(discussionID)
	if waitSeconds > 0 {
		if waitSeconds > defaultWaitSeconds {
			waitSeconds = defaultWaitSeconds
		}
		path += "?wait_seconds=" + strconv.Itoa(waitSeconds)
	}
	var out Discussion
	_, err := c.doJSON(ctx, http.MethodGet, path, c.cfg.Secret, "", nil, &out)
	return out, err
}

// WaitForDiscussion waits until the discussion reaches answered|failed|stopped.
// Uses [NEXT] wait_seconds=20 and automatically falls back to polling every
// DiscussionPollGap (default 2s) without wait_seconds when an older station returns 400.
func (c *Client) WaitForDiscussion(ctx context.Context, discussionID string) (Discussion, error) {
	useWait := true
	pollGap := c.cfg.DiscussionPollGap
	for {
		waitSec := 0
		if useWait {
			waitSec = defaultWaitSeconds
		}
		disc, err := c.GetDiscussion(ctx, discussionID, waitSec)
		if err != nil {
			if useWait && errors.Is(err, ErrBadRequest) {
				useWait = false
				continue
			}
			return Discussion{}, err
		}
		if disc.IsTerminal() {
			return disc, nil
		}
		if !useWait {
			select {
			case <-ctx.Done():
				return disc, ctx.Err()
			case <-time.After(pollGap):
			}
		}
	}
}

// GetDiscussionSource fetches the exact source text the station model read.
func (c *Client) GetDiscussionSource(ctx context.Context, discussionID string, number int) (SourceText, error) {
	path := "/v1/discussions/" + url.PathEscape(discussionID) + "/sources/" + strconv.Itoa(number)
	var out SourceText
	_, err := c.doJSON(ctx, http.MethodGet, path, c.cfg.Secret, "", nil, &out)
	return out, err
}

// StopDiscussion stops an in-progress answer and any scans it started.
func (c *Client) StopDiscussion(ctx context.Context, discussionID string) (Discussion, error) {
	var out Discussion
	path := "/v1/discussions/" + url.PathEscape(discussionID) + "/stop"
	_, err := c.doJSON(ctx, http.MethodPost, path, c.cfg.Secret, "", nil, &out)
	return out, err
}

// DeleteDiscussion permanently deletes a discussion (observations stay intact).
func (c *Client) DeleteDiscussion(ctx context.Context, discussionID string) error {
	path := "/v1/discussions/" + url.PathEscape(discussionID)
	_, err := c.doJSON(ctx, http.MethodDelete, path, c.cfg.Secret, "", nil, nil)
	return err
}

func (c *Client) recoverLostDiscussion(ctx context.Context, req DiscussionRequest) (Discussion, bool) {
	obsID := ""
	if req.About != nil {
		obsID = req.About.ObservationID
	}
	summaries, err := c.ListDiscussions(ctx, obsID, 10)
	if err != nil {
		return Discussion{}, false
	}
	want := strings.TrimSpace(req.Question)
	cutoff := time.Now().UTC().Add(-2 * time.Minute)
	for _, s := range summaries {
		if strings.TrimSpace(s.FirstQuestion) == want && s.CreatedAt.After(cutoff) {
			disc, err := c.GetDiscussion(ctx, s.ID, 0)
			if err == nil {
				return disc, true
			}
		}
	}
	return Discussion{}, false
}
