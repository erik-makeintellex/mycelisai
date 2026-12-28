package aetherrf

import "time"

// Mode constants matching AetherRF api/schemas/common.yaml#/Mode.
const (
	ModeHackRF     = "hackrf"
	ModeSimulation = "simulation"
)

// Me mirrors GET /v1/me (api/schemas/jobs.yaml#/Me).
type Me struct {
	Kind     string       `json:"kind"`
	ClientID string       `json:"client_id"`
	Name     string       `json:"name,omitempty"`
	Local    bool         `json:"local"`
	Scopes   []string     `json:"scopes"`
	Profiles []string     `json:"profiles"`
	GrantID  string       `json:"grant_id,omitempty"`
	AgentID  string       `json:"agent_id,omitempty"`
	TeamID   string       `json:"team_id,omitempty"`
	RunID    string       `json:"run_id,omitempty"`
	Discuss  *DiscussInfo `json:"discuss,omitempty"`
	Grant    *GrantQuota  `json:"grant,omitempty"`
}

// DiscussInfo lists owner-configured models available to /v1/discussions.
type DiscussInfo struct {
	Connections []DiscussConnection `json:"connections"`
}

// DiscussConnection identifies one connected station model.
type DiscussConnection struct {
	Name  string `json:"name"`
	Model string `json:"model"`
}

// GrantQuota reports remaining quota for an agent grant token.
type GrantQuota struct {
	ExpiresAt time.Time `json:"expires_at"`
	MaxJobs   int       `json:"max_jobs"`
	JobsUsed  int       `json:"jobs_used"`
}

// Station mirrors GET /v1/station (api/schemas/station.yaml#/Station).
type Station struct {
	StationID string          `json:"station_id"`
	Mode      string          `json:"mode"`
	Version   string          `json:"version"`
	Now       time.Time       `json:"now"`
	Session   StationSession  `json:"session"`
	Receiver  StationReceiver `json:"receiver"`
	Journal   StationJournal  `json:"journal"`
	Hold      *StationHold    `json:"hold,omitempty"`
}

type StationSession struct {
	ID              string    `json:"id"`
	StartedAt       time.Time `json:"started_at"`
	LastHeartbeatAt time.Time `json:"last_heartbeat_at"`
}

type StationReceiver struct {
	State          string            `json:"state"`
	Reason         string            `json:"reason,omitempty"`
	Detail         string            `json:"detail,omitempty"`
	Since          *time.Time        `json:"since,omitempty"`
	HardwareSerial string            `json:"hardware_serial,omitempty"`
	ActiveJobID    string            `json:"active_job_id,omitempty"`
	Progress       *ReceiverProgress `json:"progress,omitempty"`
	StopRequested  bool              `json:"stop_requested,omitempty"`
}

type ReceiverProgress struct {
	SweepsDone  int `json:"sweeps_done"`
	SweepsTotal int `json:"sweeps_total"`
}

type StationJournal struct {
	State     string `json:"state"`
	Detail    string `json:"detail,omitempty"`
	SizeBytes int64  `json:"size_bytes"`
}

type StationHold struct {
	Since time.Time `json:"since"`
}

// Profile mirrors api/schemas/station.yaml#/Profile.
type Profile struct {
	ID                 string  `json:"id"`
	Title              string  `json:"title,omitempty"`
	Class              string  `json:"class"`
	MaxDurationSeconds float64 `json:"max_duration_seconds,omitempty"`
	Source             string  `json:"source,omitempty"`
}

// GrantRequest mirrors POST /v1/grants request body.
type GrantRequest struct {
	AgentID    string   `json:"agent_id"`
	TeamID     string   `json:"team_id"`
	RunID      string   `json:"run_id"`
	Scopes     []string `json:"scopes"`
	Profiles   []string `json:"profiles"`
	TTLSeconds int      `json:"ttl_seconds"`
	MaxJobs    int      `json:"max_jobs"`
}

// Grant mirrors api/schemas/jobs.yaml#/Grant (without secret token).
type Grant struct {
	ID        string    `json:"id"`
	ClientID  string    `json:"client_id"`
	AgentID   string    `json:"agent_id"`
	TeamID    string    `json:"team_id"`
	RunID     string    `json:"run_id"`
	Scopes    []string  `json:"scopes"`
	Profiles  []string  `json:"profiles"`
	MaxJobs   int       `json:"max_jobs"`
	JobsUsed  int       `json:"jobs_used"`
	State     string    `json:"state"`
	ExpiresAt time.Time `json:"expires_at"`
}

// MintedGrant extends Grant with the one-time token (never logged or persisted).
type MintedGrant struct {
	Grant
	Token string `json:"token"`
}

// Range specifies whole-MHz bounds for look-closer scans.
type Range struct {
	FromHz int64 `json:"from_hz"`
	ToHz   int64 `json:"to_hz"`
}

// JobRequest mirrors POST /v1/jobs request body.
type JobRequest struct {
	ProfileID          string `json:"profile_id"`
	StartWithinSeconds int    `json:"start_within_seconds"`
	ParentJobID        string `json:"parent_job_id,omitempty"`
	BinWidthHz         int64  `json:"bin_width_hz,omitempty"`
	Range              *Range `json:"range,omitempty"`
}

// Job mirrors api/schemas/jobs.yaml#/Job.
type Job struct {
	ID            string     `json:"id"`
	Kind          string     `json:"kind"`
	State         string     `json:"state"`
	ProfileID     string     `json:"profile_id"`
	DutyID        string     `json:"duty_id,omitempty"`
	RequestedAt   time.Time  `json:"requested_at"`
	StartedAt     *time.Time `json:"started_at,omitempty"`
	EndedAt       *time.Time `json:"ended_at,omitempty"`
	Reason        string     `json:"reason,omitempty"`
	Detail        string     `json:"detail,omitempty"`
	ObservationID string     `json:"observation_id,omitempty"`
	ParentJobID   string     `json:"parent_job_id,omitempty"`
	Range         *Range     `json:"range,omitempty"`
	ClientID      string     `json:"client_id,omitempty"`
	GrantID       string     `json:"grant_id,omitempty"`
	AgentID       string     `json:"agent_id,omitempty"`
	TeamID        string     `json:"team_id,omitempty"`
	RunID         string     `json:"run_id,omitempty"`
}

// IsTerminal reports whether a job has reached an immutable end state.
func (j Job) IsTerminal() bool {
	switch j.State {
	case "succeeded", "failed", "expired", "cancelled", "interrupted", "declined":
		return true
	default:
		return false
	}
}

// Observation mirrors key evidence fields from GET /v1/observations/{id}.
type Observation struct {
	ID             string         `json:"id"`
	JobID          string         `json:"job_id"`
	DutyID         string         `json:"duty_id,omitempty"`
	StationID      string         `json:"station_id"`
	HardwareSerial string         `json:"hardware_serial"`
	Mode           string         `json:"mode"`
	Profile        Profile        `json:"profile"`
	ConfigSource   string         `json:"config_source"`
	StartedAt      time.Time      `json:"started_at"`
	EndedAt        time.Time      `json:"ended_at"`
	RecordedAt     time.Time      `json:"recorded_at"`
	SpectrumState  string         `json:"spectrum_state"`
	Capture        string         `json:"capture"`
	Description    string         `json:"description"`
	Holds          []string       `json:"holds"`
	Summary        map[string]any `json:"summary,omitempty"`
	Signals        []map[string]any `json:"signals,omitempty"`
	Decoded        map[string]any `json:"decoded,omitempty"`
}

// IsSimulated reports whether this observation is made-up simulation data.
func (o Observation) IsSimulated() bool { return o.Mode == ModeSimulation }

// Coverage mirrors GET /v1/coverage.
type Coverage struct {
	Mode     string            `json:"mode"`
	From     time.Time         `json:"from"`
	To       time.Time         `json:"to"`
	Segments []CoverageSegment `json:"segments"`
	TotalsMS map[string]int64  `json:"totals_ms"`
}

type CoverageSegment struct {
	State         string    `json:"state"`
	From          time.Time `json:"from"`
	To            time.Time `json:"to"`
	Reason        string    `json:"reason,omitempty"`
	Detail        string    `json:"detail,omitempty"`
	ObservationID string    `json:"observation_id,omitempty"`
}

// Event mirrors api/schemas/evidence.yaml#/Event.
type Event struct {
	Cursor        string         `json:"cursor"`
	Type          string         `json:"type"`
	OccurredAt    time.Time      `json:"occurred_at"`
	JobID         string         `json:"job_id,omitempty"`
	ObservationID string         `json:"observation_id,omitempty"`
	DutyID        string         `json:"duty_id,omitempty"`
	ClientID      string         `json:"client_id,omitempty"`
	GrantID       string         `json:"grant_id,omitempty"`
	AgentID       string         `json:"agent_id,omitempty"`
	TeamID        string         `json:"team_id,omitempty"`
	RunID         string         `json:"run_id,omitempty"`
	Data          map[string]any `json:"data"`
	Replayed      bool           `json:"replayed,omitempty"`
	Simulated     bool           `json:"simulated,omitempty"`
}

// EventPage mirrors GET /v1/events response.
type EventPage struct {
	Events     []Event `json:"events"`
	NextCursor string  `json:"next_cursor"`
	HasMore    bool    `json:"has_more"`
}
