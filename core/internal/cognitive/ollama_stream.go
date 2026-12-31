package cognitive

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

var _ StreamingLLMProvider = (*OllamaAdapter)(nil)

type ollamaStreamFrame struct {
	Model   string `json:"model"`
	Message struct {
		Role      string           `json:"role"`
		Content   string           `json:"content"`
		Thinking  string           `json:"thinking,omitempty"`
		ToolCalls []ollamaToolCall `json:"tool_calls,omitempty"`
	} `json:"message"`
	Done            bool   `json:"done"`
	PromptEvalCount int    `json:"prompt_eval_count"`
	EvalCount       int    `json:"eval_count"`
	Error           string `json:"error,omitempty"`
}

// InferStream streams NDJSON frames from Ollama's native /api/chat endpoint,
// emitting incremental thinking/content tokens and mid-stream tool-call detections.
func (a *OllamaAdapter) InferStream(ctx context.Context, prompt string, opts InferOptions, onChunk StreamCallback) (*InferResponse, error) {
	messages := opts.Messages
	if len(messages) == 0 {
		messages = []ChatMessage{{Role: "user", Content: prompt}}
	}

	effort := ResolveThinkingEffort("", opts.ThinkingEffort, a.thinkingEffort, len(opts.Tools) > 0)
	options := map[string]any{
		"num_ctx": a.contextLength,
	}
	if opts.Temperature > 0 {
		options["temperature"] = opts.Temperature
	}
	if opts.MaxTokens > 0 {
		options["num_predict"] = opts.MaxTokens
	}
	if len(opts.Stop) > 0 {
		options["stop"] = opts.Stop
	}

	payload := ollamaChatRequest{
		Model:     a.model,
		Messages:  messages,
		Stream:    true,
		Think:     effort,
		KeepAlive: a.keepAlive,
		Options:   options,
		Tools:     buildOllamaNativeTools(opts.Tools),
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.baseURL+"/api/chat", bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	res, err := a.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ollama stream request failed: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode >= 400 {
		body, _ := io.ReadAll(io.LimitReader(res.Body, 256<<10))
		return nil, fmt.Errorf("ollama stream HTTP %d: %s", res.StatusCode, strings.TrimSpace(string(body)))
	}

	scanner := bufio.NewScanner(res.Body)
	scanner.Buffer(make([]byte, 0, 64<<10), 1<<20)

	var (
		contentBuf  strings.Builder
		toolCalls   []ollamaToolCall
		tokensUsed  int
		modelUsed   = a.model
		sawDone     bool
	)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var frame ollamaStreamFrame
		if err := json.Unmarshal([]byte(line), &frame); err != nil {
			continue
		}
		if frame.Error != "" {
			return nil, fmt.Errorf("ollama stream error: %s", frame.Error)
		}
		if frame.Model != "" {
			modelUsed = frame.Model
		}
		if frame.Message.Thinking != "" && onChunk != nil {
			if err := onChunk(StreamChunk{
				Kind:          StreamEventThinking,
				ThinkingDelta: frame.Message.Thinking,
				Provider:      "ollama",
				ModelUsed:     modelUsed,
			}); err != nil {
				return nil, err
			}
		}
		if frame.Message.Content != "" {
			contentBuf.WriteString(frame.Message.Content)
			if onChunk != nil {
				if err := onChunk(StreamChunk{
					Kind:      StreamEventToken,
					Delta:     frame.Message.Content,
					Provider:  "ollama",
					ModelUsed: modelUsed,
				}); err != nil {
					return nil, err
				}
			}
		}
		if len(frame.Message.ToolCalls) > 0 {
			for _, tc := range frame.Message.ToolCalls {
				idx := len(toolCalls)
				toolCalls = append(toolCalls, tc)
				if onChunk != nil {
					var parsedArgs map[string]any
					_ = json.Unmarshal(tc.Function.Arguments, &parsedArgs)
					if err := onChunk(StreamChunk{
						Kind:      StreamEventToolCall,
						Provider:  "ollama",
						ModelUsed: modelUsed,
						ToolCall: &StreamToolCall{
							Index:        idx,
							Name:         tc.Function.Name,
							Arguments:    parsedArgs,
							RawArguments: string(tc.Function.Arguments),
						},
					}); err != nil {
						return nil, err
					}
				}
			}
		}
		if frame.Done {
			sawDone = true
			tokensUsed = frame.PromptEvalCount + frame.EvalCount
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("ollama stream scan failed: %w", err)
	}

	finalText := contentBuf.String()
	if len(toolCalls) > 0 {
		if len(toolCalls) == 1 {
			if synth, ok := synthesizeToolCallPayload(toolCalls[0].Function.Name, string(toolCalls[0].Function.Arguments)); ok {
				finalText = synth
			}
		} else {
			finalText = synthesizeMultiToolCallsPayload(toolCalls)
		}
	}

	if onChunk != nil && sawDone {
		if err := onChunk(StreamChunk{
			Kind:       StreamEventDone,
			Provider:   "ollama",
			ModelUsed:  modelUsed,
			TokensUsed: tokensUsed,
			Done:       true,
		}); err != nil {
			return nil, err
		}
	}

	return &InferResponse{
		Text:       finalText,
		ModelUsed:  modelUsed,
		Provider:   "ollama",
		TokensUsed: tokensUsed,
	}, nil
}

func synthesizeMultiToolCallsPayload(calls []ollamaToolCall) string {
	items := make([]map[string]any, 0, len(calls))
	for _, tc := range calls {
		var args map[string]any
		if err := json.Unmarshal(tc.Function.Arguments, &args); err != nil || args == nil {
			args = map[string]any{}
		}
		items = append(items, map[string]any{
			"name":      strings.TrimSpace(tc.Function.Name),
			"arguments": args,
		})
	}
	raw, err := json.Marshal(map[string]any{"tool_calls": items})
	if err != nil {
		return ""
	}
	return string(raw)
}
