package aetherrf

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// AskInput captures Soma's ask_radio_station parameters plus run isolation metadata.
type AskInput struct {
	Question        string
	ObservationID   string
	HighlightID     string
	FrequencyHz     int64
	Depth           string // plain | technical
	DiscussionID    string // optional follow-up target
	Operate         bool   // defaults to false; requires OperateApproved=true
	OperateApproved bool   // MUST come from explicit separate approval
	RunID           string
	TeamID          string
	AgentID         string
	UserLabel       string
	IdempotencyKey  string
}

// AskStation implements Soma's ask_radio_station workflow using the broker
// secret (never a grant token), keeping discussions isolated per Mycelis run.
func (s *Service) AskStation(ctx context.Context, in AskInput) (AskResult, error) {
	if !s.Enabled() {
		return AskResult{}, ErrNotConfigured
	}
	question := strings.TrimSpace(in.Question)
	if question == "" {
		return AskResult{}, fmt.Errorf("%w: question is required", ErrBadRequest)
	}
	if in.Operate && !in.OperateApproved {
		return AskResult{}, fmt.Errorf("%w: set operate=false for read-only analysis, or provide separate explicit operator approval before enabling operate=true", ErrOperateApproval)
	}

	mode := s.CachedMode()
	if station, err := s.client.GetStation(ctx, s.cfg.Secret); err == nil {
		mode = station.Mode
		s.mu.Lock()
		s.lastMode = mode
		s.mu.Unlock()
	}

	depth := strings.TrimSpace(in.Depth)
	if depth == "" {
		depth = "plain"
	}
	idemKey := strings.TrimSpace(in.IdempotencyKey)
	if idemKey == "" {
		idemKey = buildIdemKey("ask", defaultString(in.RunID, "soma"), fmt.Sprintf("%d", time.Now().UTC().UnixNano()))
	}

	disc, err := s.submitDiscussionWithBusyRetry(ctx, in, question, depth, idemKey)
	if err != nil {
		return AskResult{}, err
	}

	rec := DiscussionRecord{
		DiscussionID:    disc.ID,
		RunID:           in.RunID,
		TeamID:          in.TeamID,
		AgentID:         in.AgentID,
		UserLabel:       in.UserLabel,
		ObservationID:   in.ObservationID,
		Question:        question,
		State:           disc.State,
		Simulated:       mode == ModeSimulation,
		OperateApproved: in.Operate && in.OperateApproved,
		IdempotencyKey:  idemKey,
	}
	_ = s.store.SaveDiscussion(ctx, rec)

	waitCtx, cancel := context.WithTimeout(ctx, s.cfg.DiscussionTimeout)
	defer cancel()

	finalDisc, err := s.client.WaitForDiscussion(waitCtx, disc.ID)
	if err != nil {
		return AskResult{}, err
	}

	rec.State = finalDisc.State
	_ = s.store.SaveDiscussion(ctx, rec)

	return buildAskResult(finalDisc, mode), nil
}

func (s *Service) submitDiscussionWithBusyRetry(ctx context.Context, in AskInput, question, depth, idemKey string) (Discussion, error) {
	for attempt := 0; attempt <= maxModelBusyRetries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return Discussion{}, ctx.Err()
			case <-time.After(s.busyBackoff):
			}
		}

		var (
			disc Discussion
			err  error
		)
		if strings.TrimSpace(in.DiscussionID) != "" {
			disc, err = s.client.AskFollowUp(ctx, in.DiscussionID, idemKey, QuestionRequest{
				Question: question,
				Depth:    depth,
				Operate:  in.Operate && in.OperateApproved,
			})
		} else {
			req := DiscussionRequest{
				Question: question,
				Depth:    depth,
				Operate:  in.Operate && in.OperateApproved,
			}
			if in.ObservationID != "" || in.HighlightID != "" || in.FrequencyHz > 0 {
				req.About = &DiscussionAbout{
					ObservationID: in.ObservationID,
					HighlightID:   in.HighlightID,
					FrequencyHz:   in.FrequencyHz,
				}
			}
			disc, err = s.client.StartDiscussion(ctx, idemKey, req)
		}
		if err == nil {
			return disc, nil
		}

		var invalid *InvalidStateError
		if errors.As(err, &invalid) && invalid.IsModelBusy() && attempt < maxModelBusyRetries {
			continue
		}
		return Discussion{}, err
	}
	return Discussion{}, ErrInvalidState
}

func buildAskResult(disc Discussion, mode string) AskResult {
	simulated := mode == ModeSimulation
	res := AskResult{
		DiscussionID:              disc.ID,
		State:                     disc.State,
		Mode:                      defaultString(mode, "unknown"),
		Simulated:                 simulated,
		InterpretationNotEvidence: true,
		MarkedClaims:              []MarkedClaim{},
		Sources:                   disc.Sources,
		ObservationIDs:            []string{},
		Proposals:                 []ScanProposal{},
		EvidenceNotice:            "Station model output is interpretation, not raw evidence. Inspect the linked observation_ids and /v1/coverage before acting.",
	}
	if simulated {
		res.EvidenceNotice = "SIMULATED DATA (mode=simulation): made-up station data; never mix with live observations or raise live alarms. " + res.EvidenceNotice
	}
	if res.Sources == nil {
		res.Sources = []DiscussionSource{}
	}

	obsSeen := map[string]struct{}{}
	addObs := func(id string) {
		if id == "" {
			return
		}
		if _, ok := obsSeen[id]; !ok {
			obsSeen[id] = struct{}{}
			res.ObservationIDs = append(res.ObservationIDs, id)
		}
	}
	addObs(disc.About.ObservationID)
	for _, src := range disc.Sources {
		if id, _ := src.Arguments["observation_id"].(string); id != "" {
			addObs(id)
		}
		if id, _ := src.Shows["observation_id"].(string); id != "" {
			addObs(id)
		}
	}

	if len(disc.Turns) > 0 {
		last := disc.Turns[len(disc.Turns)-1]
		res.Model = last.Model
		res.Operate = last.Operate
		res.Scans = last.Scans
		res.Reason = last.Reason
		res.Advice = last.Advice
		if last.Proposals != nil {
			res.Proposals = last.Proposals
		}
		for _, sc := range last.Scans {
			addObs(sc.ObservationID)
		}
		var sb strings.Builder
		for _, part := range last.Parts {
			sb.WriteString(part.Text)
			if part.Kind == "unknown_source" || part.Kind == "not_found" {
				res.MarkedClaims = append(res.MarkedClaims, MarkedClaim{
					Kind: part.Kind,
					Text: part.Text,
				})
			}
		}
		res.AnswerText = sb.String()
	}

	return res
}
