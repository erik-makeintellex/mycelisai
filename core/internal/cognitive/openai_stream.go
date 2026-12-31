package cognitive

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	openai "github.com/sashabaranov/go-openai"
)

var _ StreamingLLMProvider = (*OpenAIAdapter)(nil)

type pendingOpenAIToolCall struct {
	name string
	args strings.Builder
}

// InferStream streams SSE deltas from OpenAI / vLLM / OpenAI-compatible endpoints,
// emitting incremental tokens and mid-stream tool call notifications.
func (a *OpenAIAdapter) InferStream(ctx context.Context, prompt string, opts InferOptions, onChunk StreamCallback) (*InferResponse, error) {
	var messages []openai.ChatCompletionMessage
	if len(opts.Messages) > 0 {
		messages = make([]openai.ChatCompletionMessage, len(opts.Messages))
		for i, m := range opts.Messages {
			messages[i] = openai.ChatCompletionMessage{Role: m.Role, Content: m.Content}
		}
	} else {
		messages = []openai.ChatCompletionMessage{{Role: "user", Content: prompt}}
	}

	reqBody := openai.ChatCompletionRequest{
		Model:       a.model,
		Messages:    messages,
		Temperature: float32(opts.Temperature),
		MaxTokens:   opts.MaxTokens,
		Stop:        opts.Stop,
		Stream:      true,
	}

	stream, err := a.client.CreateChatCompletionStream(ctx, reqBody)
	if err != nil {
		return nil, fmt.Errorf("openai stream failed: %w", err)
	}
	defer stream.Close()

	var (
		contentBuf  strings.Builder
		modelUsed   = a.model
		toolBuffers = make(map[int]*pendingOpenAIToolCall)
	)

	for {
		resp, recvErr := stream.Recv()
		if errors.Is(recvErr, io.EOF) {
			break
		}
		if recvErr != nil {
			return nil, fmt.Errorf("openai stream recv failed: %w", recvErr)
		}
		if resp.Model != "" {
			modelUsed = resp.Model
		}
		if len(resp.Choices) == 0 {
			continue
		}
		delta := resp.Choices[0].Delta
		if delta.Content != "" {
			contentBuf.WriteString(delta.Content)
			if onChunk != nil {
				if cbErr := onChunk(StreamChunk{
					Kind:      StreamEventToken,
					Delta:     delta.Content,
					Provider:  "openai",
					ModelUsed: modelUsed,
				}); cbErr != nil {
					return nil, cbErr
				}
			}
		}
		for _, tc := range delta.ToolCalls {
			idx := 0
			if tc.Index != nil {
				idx = *tc.Index
			}
			buf, ok := toolBuffers[idx]
			if !ok {
				buf = &pendingOpenAIToolCall{}
				toolBuffers[idx] = buf
			}
			if tc.Function.Name != "" {
				buf.name = tc.Function.Name
			}
			if tc.Function.Arguments != "" {
				buf.args.WriteString(tc.Function.Arguments)
			}
		}
	}

	finalText := contentBuf.String()
	if len(toolBuffers) > 0 {
		indices := make([]int, 0, len(toolBuffers))
		for idx := range toolBuffers {
			indices = append(indices, idx)
		}
		sort.Ints(indices)
		items := make([]map[string]any, 0, len(indices))
		for _, idx := range indices {
			tb := toolBuffers[idx]
			rawArgs := tb.args.String()
			var parsedArgs map[string]any
			_ = json.Unmarshal([]byte(rawArgs), &parsedArgs)
			if parsedArgs == nil {
				parsedArgs = map[string]any{}
			}
			if onChunk != nil {
				if cbErr := onChunk(StreamChunk{
					Kind:      StreamEventToolCall,
					Provider:  "openai",
					ModelUsed: modelUsed,
					ToolCall: &StreamToolCall{
						Index:        idx,
						Name:         tb.name,
						Arguments:    parsedArgs,
						RawArguments: rawArgs,
					},
				}); cbErr != nil {
					return nil, cbErr
				}
			}
			items = append(items, map[string]any{"name": tb.name, "arguments": parsedArgs})
		}
		if len(items) == 1 {
			if raw, mErr := json.Marshal(map[string]any{"tool_call": items[0]}); mErr == nil {
				finalText = string(raw)
			}
		} else if raw, mErr := json.Marshal(map[string]any{"tool_calls": items}); mErr == nil {
			finalText = string(raw)
		}
	}

	if onChunk != nil {
		if cbErr := onChunk(StreamChunk{
			Kind:      StreamEventDone,
			Provider:  "openai",
			ModelUsed: modelUsed,
			Done:      true,
		}); cbErr != nil {
			return nil, cbErr
		}
	}

	return &InferResponse{
		Text:      finalText,
		ModelUsed: modelUsed,
		Provider:  "openai",
	}, nil
}
