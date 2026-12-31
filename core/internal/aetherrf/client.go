package aetherrf

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const (
	maxTransientRetries = 2
	baseRetryDelay      = 150 * time.Millisecond
)

// Client speaks the AetherRF OpenAPI v1 HTTP contract with typed error
// classification, stored idempotency keys, and zero secret/token logging.
type Client struct {
	cfg        Config
	httpClient *http.Client
	store      *Store
	retryDelay time.Duration
}

// NewClient constructs an AetherRF HTTP client backed by store.
func NewClient(cfg Config, store *Store, httpClient *http.Client) *Client {
	norm := cfg.Normalized()
	if store == nil {
		store = NewStore(nil)
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: norm.HTTPTimeout}
	}
	return &Client{
		cfg:        norm,
		httpClient: httpClient,
		store:      store,
		retryDelay: baseRetryDelay,
	}
}

// Config returns a copy of the normalized configuration (secret redacted in logs/JSON).
func (c *Client) Config() Config { return c.cfg }

// Store returns the backing idempotency/state store.
func (c *Client) Store() *Store { return c.store }

// GetMe returns caller identity, scopes, profiles, and discuss availability.
func (c *Client) GetMe(ctx context.Context, bearerToken string) (Me, error) {
	var out Me
	_, err := c.doJSON(ctx, http.MethodGet, "/v1/me", bearerToken, "", nil, &out)
	return out, err
}

// GetStation returns station identity, mode (hackrf|simulation), receiver state, and hold.
func (c *Client) GetStation(ctx context.Context, bearerToken string) (Station, error) {
	var out Station
	_, err := c.doJSON(ctx, http.MethodGet, "/v1/station", bearerToken, "", nil, &out)
	return out, err
}

// ListProfiles returns station-owned scan profiles.
func (c *Client) ListProfiles(ctx context.Context, bearerToken string) ([]Profile, error) {
	var wrap struct {
		Profiles []Profile `json:"profiles"`
	}
	_, err := c.doJSON(ctx, http.MethodGet, "/v1/profiles", bearerToken, "", nil, &wrap)
	return wrap.Profiles, err
}

// GetCoverage checks what the station observed or missed across [from, to].
func (c *Client) GetCoverage(ctx context.Context, bearerToken string, from, to time.Time, dutyID string) (Coverage, error) {
	q := url.Values{}
	q.Set("from", from.UTC().Format(time.RFC3339))
	q.Set("to", to.UTC().Format(time.RFC3339))
	if dutyID != "" {
		q.Set("duty_id", dutyID)
	}
	var out Coverage
	_, err := c.doJSON(ctx, http.MethodGet, "/v1/coverage?"+q.Encode(), bearerToken, "", nil, &out)
	return out, err
}

// GetObservation reads one observation by ID (never touches the radio).
func (c *Client) GetObservation(ctx context.Context, bearerToken, observationID string) (Observation, error) {
	var out Observation
	_, err := c.doJSON(ctx, http.MethodGet, "/v1/observations/"+url.PathEscape(observationID), bearerToken, "", nil, &out)
	return out, err
}

// GetObservationChanges reads changes for an observation, preserving explained=false entries verbatim.
func (c *Client) GetObservationChanges(ctx context.Context, bearerToken, observationID, baselineID string) (map[string]any, error) {
	path := "/v1/observations/" + url.PathEscape(observationID) + "/changes"
	if baselineID != "" {
		path += "?baseline_id=" + url.QueryEscape(baselineID)
	}
	var out map[string]any
	_, err := c.doJSON(ctx, http.MethodGet, path, bearerToken, "", nil, &out)
	return out, err
}

// GetObservationHighlights reads highlights for an observation.
func (c *Client) GetObservationHighlights(ctx context.Context, bearerToken, observationID string) (map[string]any, error) {
	path := "/v1/observations/" + url.PathEscape(observationID) + "/highlights"
	var out map[string]any
	_, err := c.doJSON(ctx, http.MethodGet, path, bearerToken, "", nil, &out)
	return out, err
}

// MintGrant requests a short-lived grant using the broker secret and a stored Idempotency-Key.
// Returns (grant, created, err): created=true on 201 (token present), created=false on 200 (token omitted).
func (c *Client) MintGrant(ctx context.Context, idemKey string, req GrantRequest) (MintedGrant, bool, error) {
	var out MintedGrant
	status, err := c.doIdempotentJSON(ctx, http.MethodPost, "/v1/grants", c.cfg.Secret, "mint_grant", idemKey, req, &out)
	if err != nil {
		return MintedGrant{}, false, err
	}
	_ = c.store.CompleteIdempotencyKey(ctx, idemKey, out.ID, "completed")
	return out, status == http.StatusCreated && out.Token != "", nil
}

// RevokeGrant revokes a grant and stops any queued or running scans under it.
func (c *Client) RevokeGrant(ctx context.Context, grantID string) (Grant, error) {
	var out Grant
	_, err := c.doJSON(ctx, http.MethodPost, "/v1/grants/"+url.PathEscape(grantID)+"/revoke", c.cfg.Secret, "", nil, &out)
	return out, err
}

// SubmitJob submits one bounded scan using an agent grant token and stored Idempotency-Key.
func (c *Client) SubmitJob(ctx context.Context, grantToken, idemKey string, req JobRequest) (Job, error) {
	var out Job
	_, err := c.doIdempotentJSON(ctx, http.MethodPost, "/v1/jobs", grantToken, "submit_job", idemKey, req, &out)
	if err != nil {
		return Job{}, err
	}
	_ = c.store.CompleteIdempotencyKey(ctx, idemKey, out.ID, "completed")
	return out, nil
}

// GetJob polls a job status with the given token (grant or broker).
func (c *Client) GetJob(ctx context.Context, bearerToken, jobID string) (Job, error) {
	var out Job
	_, err := c.doJSON(ctx, http.MethodGet, "/v1/jobs/"+url.PathEscape(jobID), bearerToken, "", nil, &out)
	return out, err
}

// WaitForJob polls GET /v1/jobs/{id} until the job reaches a terminal state.
func (c *Client) WaitForJob(ctx context.Context, bearerToken, jobID string, pollInterval time.Duration) (Job, error) {
	if pollInterval <= 0 {
		pollInterval = time.Second
	}
	for {
		job, err := c.GetJob(ctx, bearerToken, jobID)
		if err != nil {
			return Job{}, err
		}
		if job.IsTerminal() {
			return job, nil
		}
		select {
		case <-ctx.Done():
			return job, ctx.Err()
		case <-time.After(pollInterval):
		}
	}
}

// ListEvents reads durable station events after cursor (oldest first).
func (c *Client) ListEvents(ctx context.Context, after string, limit int) (EventPage, error) {
	q := url.Values{}
	if after != "" {
		q.Set("after", after)
	}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	path := "/v1/events"
	if encoded := q.Encode(); encoded != "" {
		path += "?" + encoded
	}
	var out EventPage
	_, err := c.doJSON(ctx, http.MethodGet, path, c.cfg.Secret, "", nil, &out)
	return out, err
}
