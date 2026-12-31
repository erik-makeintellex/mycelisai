package aetherrf

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"
)

// EventHandler receives station events in order. Replayed events carry
// Replayed=true and MUST NEVER trigger alerts again; Simulated=true events
// MUST NEVER trigger live alarms or mix with live evidence.
type EventHandler func(ctx context.Context, ev Event)

// EventFollower polls GET /v1/events?after=<cursor>, persists next_cursor,
// recovers cleanly from 410 cursor_expired gaps, and survives station downtime.
type EventFollower struct {
	client       *Client
	store        *Store
	stationKey   string
	pollInterval time.Duration
	handler      EventHandler

	mu          sync.RWMutex
	lastCursor  CursorState
	reachable   bool
	lastMode    string
	lastErr     string
	initialized bool
}

// NewEventFollower creates a durable event follower for the station.
func NewEventFollower(client *Client, store *Store, handler EventHandler) *EventFollower {
	if store == nil && client != nil {
		store = client.Store()
	}
	cfg := Config{}
	if client != nil {
		cfg = client.Config()
	}
	return &EventFollower{
		client:       client,
		store:        store,
		stationKey:   cfg.StationKey(),
		pollInterval: cfg.EventPollInterval,
		handler:      handler,
	}
}

// State returns the latest persisted cursor and gap counters.
func (f *EventFollower) State(ctx context.Context) CursorState {
	f.mu.RLock()
	if f.initialized {
		st := f.lastCursor
		f.mu.RUnlock()
		return st
	}
	f.mu.RUnlock()
	if f.store != nil {
		if st, err := f.store.LoadCursor(ctx, f.stationKey); err == nil {
			f.mu.Lock()
			f.lastCursor = st
			f.initialized = true
			f.mu.Unlock()
			return st
		}
	}
	return CursorState{StationKey: f.stationKey}
}

// PollOnce advances the follower through all currently available pages,
// persisting next_cursor after each page. Returns events processed.
func (f *EventFollower) PollOnce(ctx context.Context, currentMode string) ([]Event, error) {
	if f.client == nil || !f.client.Config().Enabled() {
		return nil, ErrNotConfigured
	}
	st, err := f.store.LoadCursor(ctx, f.stationKey)
	if err != nil {
		return nil, err
	}

	var delivered []Event
	replayed := false

	for pageNum := 0; pageNum < 20; pageNum++ {
		page, err := f.client.ListEvents(ctx, st.Cursor, 100)
		if err != nil {
			var expired *CursorExpiredError
			if errors.As(err, &expired) && expired.OldestCursor != "" {
				now := time.Now().UTC()
				st.Cursor = expired.OldestCursor
				st.GapsRecorded++
				st.LastGapAt = &now
				st.LastGapMissed = expired.MissedEvents
				if saveErr := f.store.SaveCursor(ctx, st); saveErr != nil {
					return delivered, saveErr
				}
				f.recordState(st, true, currentMode, "")
				// Events recovered after a gap are historical replays: never re-alert.
				replayed = true
				continue
			}

			f.recordState(st, false, currentMode, err.Error())
			return delivered, err
		}

		for _, ev := range page.Events {
			ev.Replayed = replayed
			if currentMode == ModeSimulation {
				ev.Simulated = true
			}
			if modeVal, ok := ev.Data["mode"].(string); ok && modeVal == ModeSimulation {
				ev.Simulated = true
			}
			delivered = append(delivered, ev)
			if f.handler != nil {
				f.handler(ctx, ev)
			}
			t := ev.OccurredAt
			st.LastEventAt = &t
		}

		if page.NextCursor != "" {
			st.Cursor = page.NextCursor
		}
		if err := f.store.SaveCursor(ctx, st); err != nil {
			return delivered, err
		}
		f.recordState(st, true, currentMode, "")

		if !page.HasMore || len(page.Events) == 0 {
			break
		}
	}

	return delivered, nil
}

// Start runs the background polling loop until ctx is cancelled.
// Station offline errors are recorded calmly and polling resumes automatically.
func (f *EventFollower) Start(ctx context.Context, modeFn func() string) {
	if f.client == nil || !f.client.Config().Enabled() {
		return
	}
	interval := f.pollInterval
	if interval <= 0 {
		interval = defaultEventPollInterval
	}

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		// Initial poll on startup (best-effort; never blocks Mycelis boot).
		mode := ""
		if modeFn != nil {
			mode = modeFn()
		}
		if _, err := f.PollOnce(ctx, mode); err != nil && !errors.Is(err, context.Canceled) {
			log.Printf("aetherrf follower: station currently unreachable (%v); will resume from stored cursor", err)
		}

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				mode := ""
				if modeFn != nil {
					mode = modeFn()
				}
				_, _ = f.PollOnce(ctx, mode)
			}
		}
	}()
}

func (f *EventFollower) recordState(st CursorState, reachable bool, mode, errMsg string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lastCursor = st
	f.reachable = reachable
	if mode != "" {
		f.lastMode = mode
	}
	f.lastErr = errMsg
	f.initialized = true
}
