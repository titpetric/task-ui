package note

import (
	"encoding/json"
)

// liveEvent is the part of a stream-json line a live turn reads.
type liveEvent struct {
	Type    string `json:"type"`
	Subtype string `json:"subtype"`
	Message struct {
		ID      string `json:"id"`
		Content []struct {
			Type      string          `json:"type"`
			Text      string          `json:"text"`
			Thinking  string          `json:"thinking"`
			Name      string          `json:"name"`
			ID        string          `json:"id"`
			Input     json.RawMessage `json:"input"`
			Content   json.RawMessage `json:"content"`
			ToolUseID string          `json:"tool_use_id"`
			IsError   bool            `json:"is_error"`
		} `json:"content"`
	} `json:"message"`
	Result       string                    `json:"result"`
	IsError      bool                      `json:"is_error"`
	DurationMS   int64                     `json:"duration_ms"`
	NumTurns     int                       `json:"num_turns"`
	Model        string                    `json:"model"`
	SessionID    string                    `json:"session_id"`
	Usage        liveUsage                 `json:"usage"`
	ModelUsage   map[string]liveModelUsage `json:"modelUsage"`
	TotalCostUSD float64                   `json:"total_cost_usd"`
}

// liveUsage holds one request's token counts.
type liveUsage struct {
	InputTokens              int `json:"input_tokens"`
	OutputTokens             int `json:"output_tokens"`
	CacheReadInputTokens     int `json:"cache_read_input_tokens"`
	CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
}

// liveModelUsage holds one model's totals over a turn.
type liveModelUsage struct {
	InputTokens              int     `json:"inputTokens"`
	OutputTokens             int     `json:"outputTokens"`
	CacheReadInputTokens     int     `json:"cacheReadInputTokens"`
	CacheCreationInputTokens int     `json:"cacheCreationInputTokens"`
	CostUSD                  float64 `json:"costUSD"`
}

// liveUsageOf sums what a turn read and wrote, the way a run's transcript records it.
func liveUsageOf(event liveEvent) (input, output, cached, created int, cost float64) {
	input, output = event.Usage.InputTokens, event.Usage.OutputTokens
	cached, created = event.Usage.CacheReadInputTokens, event.Usage.CacheCreationInputTokens
	cost = event.TotalCostUSD

	if len(event.ModelUsage) == 0 {
		return input, output, cached, created, cost
	}

	input, output, cached, created, cost = 0, 0, 0, 0, 0
	for _, model := range event.ModelUsage {
		input += model.InputTokens
		output += model.OutputTokens
		cached += model.CacheReadInputTokens
		created += model.CacheCreationInputTokens
		cost += model.CostUSD
	}
	if event.TotalCostUSD > 0 {
		cost = event.TotalCostUSD
	}

	return input, output, cached, created, cost
}
