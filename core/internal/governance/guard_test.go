package governance

import (
	"testing"

	pb "github.com/mycelis/core/pkg/pb/swarm"
)

func TestValidateIngress(t *testing.T) {
	// Setup Guard (mock engine not needed for Ingress check)
	g := &Guard{}

	tests := []struct {
		name    string
		subject string
		data    []byte
		wantErr bool
	}{
		{
			name:    "Valid GUI Input",
			subject: "swarm.global.input.gui.command",
			data:    []byte("hello"),
			wantErr: false,
		},
		{
			name:    "Valid Sensor Input",
			subject: "swarm.global.input.sensor.temp",
			data:    []byte("25c"),
			wantErr: false,
		},
		{
			name:    "Invalid Subject Prefix",
			subject: "swarm.internal.attack",
			data:    []byte("rm -rf"),
			wantErr: true,
		},
		{
			name:    "Payload Too Large",
			subject: "swarm.global.input.cli",
			data:    make([]byte, 2*1024*1024), // 2MB
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := g.ValidateIngress(tt.subject, tt.data)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateIngress() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestGuard_InterceptFailsClosedOnUnknownActionAndNilEngine(t *testing.T) {
	msg := &pb.MsgEnvelope{
		TeamId:        "alpha",
		SourceAgentId: "agent-1",
		Payload: &pb.MsgEnvelope_Event{
			Event: &pb.EventPayload{EventType: "mystery.action"},
		},
	}

	nilEngineGuard := &Guard{PendingBuffer: make(map[string]*pb.ApprovalRequest)}
	proceed, action, reqID := nilEngineGuard.Intercept(msg)
	if proceed || action != ActionDeny || reqID != "" {
		t.Fatalf("nil engine Intercept() = (%v, %q, %q), want (false, DENY, \"\")", proceed, action, reqID)
	}

	unknownActionGuard := &Guard{
		Engine: &Engine{
			Config: &PolicyConfig{
				Defaults: DefaultConfig{DefaultAction: "WEIRD_ACTION"},
			},
		},
		PendingBuffer: make(map[string]*pb.ApprovalRequest),
	}
	proceed, action, reqID = unknownActionGuard.Intercept(msg)
	if proceed || action != ActionDeny || reqID != "" {
		t.Fatalf("unknown action Intercept() = (%v, %q, %q), want (false, DENY, \"\")", proceed, action, reqID)
	}

	approvalGuard := &Guard{
		Engine: &Engine{
			Config: &PolicyConfig{
				Groups: []PolicyGroup{
					{
						Name:    "approval",
						Targets: []string{"*"},
						Rules:   []PolicyRule{{Intent: "mystery.action", Action: ActionRequireApproval}},
					},
				},
				Defaults: DefaultConfig{DefaultAction: ActionDeny},
			},
		},
		PendingBuffer: make(map[string]*pb.ApprovalRequest),
	}
	proceed, action, reqID = approvalGuard.Intercept(msg)
	if proceed || action != ActionRequireApproval || reqID == "" {
		t.Fatalf("approval Intercept() = (%v, %q, %q), want (false, REQUIRE_APPROVAL, non-empty)", proceed, action, reqID)
	}
}

func TestGuard_EvaluateToolCall(t *testing.T) {
	var nilGuard *Guard
	if got := nilGuard.EvaluateToolCall("t", "a", "read_file", nil); got != ActionDeny {
		t.Fatalf("nil guard EvaluateToolCall() = %q, want %q", got, ActionDeny)
	}

	emptyGuard := &Guard{}
	if got := emptyGuard.EvaluateToolCall("t", "a", "read_file", nil); got != ActionDeny {
		t.Fatalf("nil engine EvaluateToolCall() = %q, want %q", got, ActionDeny)
	}

	g, err := NewGuard("../../config/policy.yaml")
	if err != nil {
		t.Fatalf("NewGuard(real policy.yaml): %v", err)
	}

	if got := g.EvaluateToolCall("default", "agent-1", "read_file", nil); got != ActionAllow {
		t.Fatalf("EvaluateToolCall(read_file) = %q, want %q", got, ActionAllow)
	}
	if got := g.EvaluateToolCall("default", "agent-1", "write_file", nil); got != ActionDeny {
		t.Fatalf("EvaluateToolCall(write_file) = %q, want %q", got, ActionDeny)
	}
	if got := g.EvaluateToolCall("default", "agent-1", "", nil); got != ActionDeny {
		t.Fatalf("EvaluateToolCall(empty) = %q, want %q", got, ActionDeny)
	}
}
