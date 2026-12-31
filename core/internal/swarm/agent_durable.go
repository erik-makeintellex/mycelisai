package swarm

import (
	"context"
	"fmt"
	"log"

	"github.com/google/uuid"
	"github.com/mycelis/core/internal/cognitive"
	"github.com/mycelis/core/internal/runtime"
)

func (a *Agent) beginDurableSession() (*runtime.ExecutionSession, error) {
	if a.stepHydrator == nil || a.runID == "" {
		return nil, nil
	}
	return a.stepHydrator.BeginSession(a.ctx, a.runID, a.Manifest.ID)
}

func (a *Agent) inferWithSession(session *runtime.ExecutionSession, req cognitive.InferRequest) (*cognitive.InferResponse, error) {
	if session == nil {
		return a.brain.InferWithContract(a.ctx, req)
	}
	payload, _, err := session.ExecuteStep(a.ctx, runtime.StepLLMCall, a.Manifest.ID, req, func(ctx context.Context) (*runtime.StepResult, error) {
		resp, inferErr := a.brain.InferWithContract(ctx, req)
		if inferErr != nil {
			return nil, inferErr
		}
		if resp == nil {
			return nil, fmt.Errorf("empty inference response")
		}
		return &runtime.StepResult{
			OutputPayload: map[string]interface{}{
				"text":        resp.Text,
				"model_used":  resp.ModelUsed,
				"provider":    resp.Provider,
				"tokens_used": resp.TokensUsed,
			},
			OutputTokens: resp.TokensUsed,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	text, _ := payload["text"].(string)
	modelUsed, _ := payload["model_used"].(string)
	provider, _ := payload["provider"].(string)
	tokensUsed := 0
	switch v := payload["tokens_used"].(type) {
	case int:
		tokensUsed = v
	case float64:
		tokensUsed = int(v)
	}
	return &cognitive.InferResponse{
		Text:       text,
		ModelUsed:  modelUsed,
		Provider:   provider,
		TokensUsed: tokensUsed,
	}, nil
}

func (a *Agent) callToolWithSession(
	session *runtime.ExecutionSession,
	toolCtx context.Context,
	serverID uuid.UUID,
	toolName string,
	args map[string]any,
) (string, error) {
	if session == nil {
		return a.toolExecutor.CallTool(toolCtx, serverID, toolName, args)
	}
	input := map[string]interface{}{
		"server_id": serverID.String(),
		"tool":      toolName,
		"arguments": args,
	}
	payload, _, err := session.ExecuteStep(toolCtx, runtime.StepToolCall, a.Manifest.ID, input, func(ctx context.Context) (*runtime.StepResult, error) {
		out, callErr := a.toolExecutor.CallTool(ctx, serverID, toolName, args)
		if callErr != nil {
			return nil, callErr
		}
		return &runtime.StepResult{
			OutputPayload: map[string]interface{}{"output": out},
		}, nil
	})
	if err != nil {
		return "", err
	}
	out, _ := payload["output"].(string)
	return out, nil
}

func (a *Agent) hibernateOnProposal(session *runtime.ExecutionSession, toolCall *toolCallPayload) {
	if session == nil || toolCall == nil {
		return
	}
	if err := session.Hibernate(a.ctx, runtime.PauseProposalGate, map[string]interface{}{
		"tool":      toolCall.Name,
		"arguments": toolCall.Arguments,
		"agent_id":  a.Manifest.ID,
	}); err != nil {
		log.Printf("Agent [%s] hibernate on proposal failed: %v", a.Manifest.ID, err)
	}
}
