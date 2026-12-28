package aetherrf

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

func (c *Client) doIdempotentJSON(ctx context.Context, method, path, bearer, op, idemKey string, reqBody, out any) (int, error) {
	if !c.cfg.Enabled() {
		return 0, ErrNotConfigured
	}
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return 0, fmt.Errorf("marshal %s request: %w", op, err)
	}
	if _, err := c.store.ReserveIdempotencyKey(ctx, idemKey, op, HashRequest(op, payload)); err != nil {
		return 0, err
	}
	return c.doRawJSON(ctx, method, path, bearer, idemKey, payload, out)
}

func (c *Client) doJSON(ctx context.Context, method, path, bearer, idemKey string, reqBody, out any) (int, error) {
	if !c.cfg.Enabled() {
		return 0, ErrNotConfigured
	}
	var payload []byte
	if reqBody != nil {
		var err error
		payload, err = json.Marshal(reqBody)
		if err != nil {
			return 0, fmt.Errorf("marshal request: %w", err)
		}
	}
	return c.doRawJSON(ctx, method, path, bearer, idemKey, payload, out)
}

func (c *Client) doRawJSON(ctx context.Context, method, path, bearer, idemKey string, payload []byte, out any) (int, error) {
	if bearer == "" {
		bearer = c.cfg.Secret
	}
	fullURL := c.cfg.BaseURL + path
	canRetry := method == http.MethodGet || idemKey != ""

	var lastErr error
	attempts := 1
	if canRetry {
		attempts += maxTransientRetries
	}

	for attempt := 0; attempt < attempts; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return 0, ctx.Err()
			case <-time.After(c.retryDelay * time.Duration(attempt)):
			}
		}

		status, err := c.executeOnce(ctx, method, fullURL, bearer, idemKey, payload, out)
		if err == nil {
			return status, nil
		}
		lastErr = err
		var transient *TransientError
		if !canRetry || !errors.As(err, &transient) {
			return status, err
		}
	}
	return 0, lastErr
}

func (c *Client) executeOnce(ctx context.Context, method, fullURL, bearer, idemKey string, payload []byte, out any) (int, error) {
	var bodyReader io.Reader
	if len(payload) > 0 {
		bodyReader = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
	if err != nil {
		return 0, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+bearer)
	req.Header.Set("Accept", "application/json")
	if len(payload) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	if idemKey != "" {
		req.Header.Set("Idempotency-Key", idemKey)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}
		return 0, &TransientError{
			APIError: APIError{Kind: ErrTransient, Title: "no reply from station"},
			Cause:    sanitizeNetError(err, bearer),
		}
	}
	defer resp.Body.Close()

	raw, readErr := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if readErr != nil {
		return resp.StatusCode, &TransientError{
			APIError: APIError{Kind: ErrTransient, Status: resp.StatusCode, Title: "truncated station reply"},
			Cause:    readErr,
		}
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if out != nil && len(bytes.TrimSpace(raw)) > 0 {
			if err := json.Unmarshal(raw, out); err != nil {
				return resp.StatusCode, fmt.Errorf("decode station response: %w", err)
			}
		}
		return resp.StatusCode, nil
	}

	var prob Problem
	_ = json.Unmarshal(raw, &prob)
	if prob.Status == 0 {
		prob.Status = resp.StatusCode
	}
	return resp.StatusCode, classifyProblem(resp.StatusCode, prob)
}

func sanitizeNetError(err error, secret string) error {
	if err == nil || secret == "" {
		return err
	}
	msg := err.Error()
	if strings.Contains(msg, secret) {
		return errors.New(strings.ReplaceAll(msg, secret, "[redacted]"))
	}
	return err
}

func defaultString(val, fallback string) string {
	if trimmed := strings.TrimSpace(val); trimmed != "" {
		return trimmed
	}
	return fallback
}

func containsString(items []string, want string) bool {
	for _, item := range items {
		if item == want {
			return true
		}
	}
	return false
}

func buildIdemKey(prefix, scope, suffix string) string {
	raw := fmt.Sprintf("%s-%s-%s", prefix, sanitizeKeyPart(scope), sanitizeKeyPart(suffix))
	if len(raw) < 8 {
		raw += "-" + uuid.NewString()[:8]
	}
	if len(raw) > 128 {
		raw = raw[:128]
	}
	return raw
}

func sanitizeKeyPart(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, " ", "-")
	if s == "" {
		return "default"
	}
	return s
}
