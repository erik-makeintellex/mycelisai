package a2a

import (
	"fmt"
	"strings"
	"time"

	"github.com/mycelis/core/internal/runs"
	"github.com/mycelis/core/pkg/protocol"
)

// TaskStateForRun maps a Mycelis mission_runs status 1-to-1 onto canonical A2A v1.0 states.
func TaskStateForRun(runStatus string) string {
	return runs.A2AStateForRunStatus(runStatus)
}

// IsTerminalA2AState reports whether an A2A task state is terminal and immutable.
func IsTerminalA2AState(state string) bool {
	switch strings.ToUpper(strings.TrimSpace(state)) {
	case "COMPLETED", "FAILED", "CANCELED", "REJECTED":
		return true
	default:
		return false
	}
}

// BuildTaskFromRun projects a mission_run and its persisted mission_events into
// a canonical A2A v1.0 Task without leaking sensitive internal payloads.
func BuildTaskFromRun(run *runs.MissionRun, events []protocol.MissionEventEnvelope, projectID string) *Task {
	if run == nil {
		return nil
	}
	state := TaskStateForRun(run.Status)
	ts := run.StartedAt
	if run.CompletedAt != nil {
		ts = *run.CompletedAt
	}
	if ts.IsZero() {
		ts = time.Now().UTC()
	}

	task := &Task{
		ID:        run.ID,
		ContextID: run.MissionID,
		TenantID:  run.TenantID,
		ProjectID: strings.TrimSpace(projectID),
		Status: TaskStatus{
			State:     state,
			Timestamp: ts.UTC(),
		},
		Metadata: map[string]any{
			"run_depth":     run.RunDepth,
			"parent_run_id": run.ParentRunID,
			"event_count":   len(events),
		},
	}

	for _, ev := range events {
		if ev.EventType == protocol.EventArtifactCreated {
			name := "artifact"
			if raw, ok := ev.Payload["title"].(string); ok && strings.TrimSpace(raw) != "" {
				name = strings.TrimSpace(raw)
			} else if raw, ok := ev.Payload["name"].(string); ok && strings.TrimSpace(raw) != "" {
				name = strings.TrimSpace(raw)
			}
			task.Artifacts = append(task.Artifacts, Artifact{
				ArtifactID: ev.ID,
				Name:       name,
				Parts: []Part{{
					Kind: "data",
					Data: map[string]any{
						"event_id":     ev.ID,
						"source_agent": ev.SourceAgent,
						"source_team":  ev.SourceTeam,
					},
				}},
			})
		}
	}
	return task
}

// ReplayUpdatesFromEvents builds deterministic A2A SSE status/artifact update
// frames from persisted mission_events after afterEventID for mid-stream reconnects.
func ReplayUpdatesFromEvents(taskID, contextID string, events []protocol.MissionEventEnvelope, afterEventID string) []any {
	cursor := strings.TrimSpace(afterEventID)
	skip := cursor != ""
	updates := make([]any, 0, len(events))

	for _, ev := range events {
		if skip {
			if ev.ID == cursor {
				skip = false
			}
			continue
		}
		if ev.EventType == protocol.EventArtifactCreated {
			updates = append(updates, ArtifactUpdateEvent{
				Kind:      "artifactUpdate",
				TaskID:    taskID,
				ContextID: contextID,
				EventID:   ev.ID,
				Artifact: Artifact{
					ArtifactID: ev.ID,
					Name:       fmt.Sprintf("%s", ev.EventType),
					Parts: []Part{{
						Kind: "data",
						Data: map[string]any{
							"event_id":     ev.ID,
							"source_agent": ev.SourceAgent,
							"source_team":  ev.SourceTeam,
						},
					}},
				},
				Append:    false,
				LastChunk: true,
			})
			continue
		}

		mappedState := stateForEventType(ev.EventType)
		updates = append(updates, StatusUpdateEvent{
			Kind:      "statusUpdate",
			TaskID:    taskID,
			ContextID: contextID,
			EventID:   ev.ID,
			Status: TaskStatus{
				State:     mappedState,
				Timestamp: ev.EmittedAt.UTC(),
				Message: &Message{
					MessageID: ev.ID,
					Role:      "agent",
					Parts: []Part{{
						Kind: "text",
						Text: fmt.Sprintf("%s (%s)", ev.EventType, ev.SourceAgent),
					}},
				},
			},
			Final: IsTerminalA2AState(mappedState),
		})
	}
	return updates
}

func stateForEventType(evType protocol.EventType) string {
	switch evType {
	case protocol.EventMissionCompleted:
		return "COMPLETED"
	case protocol.EventMissionFailed:
		return "FAILED"
	case protocol.EventMissionCancelled:
		return "CANCELED"
	case protocol.EventRunHibernated, protocol.EventBudgetPaused:
		return "INPUT_REQUIRED"
	case protocol.EventA2ATaskSubmitted:
		return "SUBMITTED"
	default:
		return "WORKING"
	}
}
