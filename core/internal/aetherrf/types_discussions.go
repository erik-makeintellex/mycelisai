package aetherrf

import "time"

// DiscussionAbout scopes a new discussion to a record, highlight, or frequency.
type DiscussionAbout struct {
	ObservationID string `json:"observation_id,omitempty"`
	HighlightID   string `json:"highlight_id,omitempty"`
	FrequencyHz   int64  `json:"frequency_hz,omitempty"`
}

// DiscussionRequest mirrors POST /v1/discussions.
type DiscussionRequest struct {
	Question   string           `json:"question"`
	Depth      string           `json:"depth,omitempty"`
	Operate    bool             `json:"operate,omitempty"`
	TimeZone   string           `json:"time_zone,omitempty"`
	About      *DiscussionAbout `json:"about,omitempty"`
	Connection string           `json:"connection,omitempty"`
}

// QuestionRequest mirrors POST /v1/discussions/{id}/questions.
type QuestionRequest struct {
	Question string `json:"question"`
	Depth    string `json:"depth,omitempty"`
	Operate  bool   `json:"operate,omitempty"`
	TimeZone string `json:"time_zone,omitempty"`
}

// DiscussionSummary mirrors GET /v1/discussions list entries.
type DiscussionSummary struct {
	ID            string          `json:"id"`
	About         DiscussionAbout `json:"about"`
	FirstQuestion string          `json:"first_question"`
	Connection    string          `json:"connection"`
	ClientID      string          `json:"client_id,omitempty"`
	State         string          `json:"state"`
	Questions     int             `json:"questions"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

// Discussion mirrors api/schemas/discussions.yaml#/Discussion.
type Discussion struct {
	ID         string             `json:"id"`
	About      DiscussionAbout    `json:"about"`
	Connection string             `json:"connection"`
	ClientID   string             `json:"client_id,omitempty"`
	State      string             `json:"state"`
	CreatedAt  time.Time          `json:"created_at"`
	UpdatedAt  time.Time          `json:"updated_at"`
	ExpiresAt  time.Time          `json:"expires_at"`
	Turns      []DiscussionTurn   `json:"turns"`
	Sources    []DiscussionSource `json:"sources"`
}

// IsTerminal reports whether the discussion answer is no longer in progress.
func (d Discussion) IsTerminal() bool {
	return d.State == "answered" || d.State == "failed" || d.State == "stopped"
}

// DiscussionTurn mirrors api/schemas/discussions.yaml#/Turn.
type DiscussionTurn struct {
	Question string              `json:"question"`
	Depth    string              `json:"depth"`
	State    string              `json:"state"`
	Model    string              `json:"model"`
	AskedAt  time.Time           `json:"asked_at"`
	EndedAt  *time.Time          `json:"ended_at,omitempty"`
	Doing    string              `json:"doing,omitempty"`
	LookedUp bool                `json:"looked_up"`
	Cut      bool                `json:"cut,omitempty"`
	Parts    []AnswerPart        `json:"parts"`
	Operate  bool                `json:"operate,omitempty"`
	Scans    []DiscussionScan    `json:"scans,omitempty"`
	Proposals []ScanProposal     `json:"proposals"`
	Reason   string              `json:"reason,omitempty"`
	Detail   string              `json:"detail,omitempty"`
	Advice   string              `json:"advice,omitempty"`
}

// AnswerPart mirrors api/schemas/discussions.yaml#/AnswerPart.
type AnswerPart struct {
	Text   string `json:"text"`
	Kind   string `json:"kind"` // text | source | unknown_source | not_found
	Source int    `json:"source,omitempty"`
}

// DiscussionScan mirrors Turn.scans entries started under operate=true.
type DiscussionScan struct {
	JobID         string `json:"job_id"`
	ProfileID     string `json:"profile_id"`
	Title         string `json:"title"`
	Why           string `json:"why"`
	State         string `json:"state"`
	Reason        string `json:"reason,omitempty"`
	ObservationID string `json:"observation_id,omitempty"`
}

// ScanProposal mirrors Turn.proposals entries suggested by the station model.
type ScanProposal struct {
	ProfileID string `json:"profile_id"`
	Title     string `json:"title"`
	Range     *Range `json:"range,omitempty"`
	Why       string `json:"why"`
	MayStart  bool   `json:"may_start"`
}

// DiscussionSource mirrors api/schemas/discussions.yaml#/DiscussionSource.
type DiscussionSource struct {
	Number    int            `json:"number"`
	Title     string         `json:"title"`
	Tool      string         `json:"tool"`
	Arguments map[string]any `json:"arguments"`
	At        time.Time      `json:"at"`
	Shortened bool           `json:"shortened"`
	Shows     map[string]any `json:"shows,omitempty"`
}

// SourceText mirrors GET /v1/discussions/{id}/sources/{number}.
type SourceText struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
	Text   string `json:"text"`
}

// MarkedClaim highlights unsupported model output (unknown_source / not_found)
// so UI and agents never mistake unverified model assertions for station facts.
type MarkedClaim struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
}

// AskResult separates model interpretation from underlying station evidence.
type AskResult struct {
	DiscussionID              string             `json:"discussion_id"`
	State                     string             `json:"state"`
	Mode                      string             `json:"mode"`
	Simulated                 bool               `json:"simulated"`
	InterpretationNotEvidence bool               `json:"interpretation_not_evidence"`
	AnswerText                string             `json:"answer_text"`
	Model                     string             `json:"model,omitempty"`
	MarkedClaims              []MarkedClaim      `json:"marked_claims"`
	Sources                   []DiscussionSource `json:"sources"`
	ObservationIDs            []string           `json:"observation_ids"`
	Proposals                 []ScanProposal     `json:"proposals"`
	Scans                     []DiscussionScan   `json:"scans,omitempty"`
	Operate                   bool               `json:"operate"`
	Reason                    string             `json:"reason,omitempty"`
	Advice                    string             `json:"advice,omitempty"`
	EvidenceNotice            string             `json:"evidence_notice"`
}

// CursorState tracks persisted event follower progress and 410 gap history.
type CursorState struct {
	StationKey    string     `json:"station_key"`
	Cursor        string     `json:"cursor"`
	LastEventAt   *time.Time `json:"last_event_at,omitempty"`
	GapsRecorded  int        `json:"gaps_recorded"`
	LastGapAt     *time.Time `json:"last_gap_at,omitempty"`
	LastGapMissed int        `json:"last_gap_missed"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// StatusSnapshot powers GET /api/v1/aetherrf/status and the Midnight Cortex card.
// Never contains AETHERRF_SECRET or any grant token.
type StatusSnapshot struct {
	Configured      bool                `json:"configured"`
	Reachable       bool                `json:"reachable"`
	ReceiveOnly     bool                `json:"receive_only"`
	StationID       string              `json:"station_id,omitempty"`
	StationVersion  string              `json:"version,omitempty"`
	Mode            string              `json:"mode"` // hackrf | simulation | unknown
	Simulated       bool                `json:"simulated"`
	ReceiverState   string              `json:"receiver_state"`
	ReceiverReason  string              `json:"receiver_reason,omitempty"`
	EmergencyStop   bool                `json:"emergency_stop"`
	HoldSince       *time.Time          `json:"hold_since,omitempty"`
	BrokerKind      string              `json:"kind,omitempty"`
	Scopes          []string            `json:"scopes"`
	Profiles        []string            `json:"profiles"`
	ModelAvailable  bool                `json:"model_available"`
	Models          []DiscussConnection `json:"models"`
	MCPAvailable    *bool               `json:"mcp_available,omitempty"`
	ActiveGrants    int                 `json:"active_grants"`
	Cursor          string              `json:"cursor,omitempty"`
	EventGaps       int                 `json:"event_gaps"`
	Error           string              `json:"error,omitempty"`
	CheckedAt       time.Time           `json:"checked_at"`
}
