package domain

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

type ToolSummary struct {
	Quantity json.Number `json:"quantity"`
	Cost     json.Number `json:"cost_usd"`
	Events  int         `json:"events"`
}

type Summary struct {
	DeveloperID string                 `json:"developer_id"`
	Month       string                 `json:"month"`
	TotalCost   json.Number            `json:"total_cost_usd"`
	TotalEvents int                    `json:"total_events"`
	ByTool      map[string]ToolSummary `json:"by_tool"`
	LastActivity *time.Time            `json:"last_activity"`
}

type totals struct {
	quantity decimal.Decimal
	cost decimal.Decimal
	events int
}

// CalculateSummary aggregates compatible units separately, with exact decimal addition.
// The caller supplies only events for the requested developer and month.
func CalculateSummary(developer, month string, events []Event) Summary {
	byTool := map[string]totals{
		"devin": {}, "copilot": {}, "bedrock": {},
	}
	totalCost := decimal.Zero
	s := Summary{DeveloperID: developer, Month: month, ByTool: make(map[string]ToolSummary), TotalEvents: len(events)}
	for _, e := range events {
		a := byTool[e.Tool]
		a.quantity = a.quantity.Add(e.Quantity)
		a.cost = a.cost.Add(e.Cost)
		a.events++
		byTool[e.Tool] = a
		totalCost = totalCost.Add(e.Cost)
		if s.LastActivity == nil || e.Timestamp.After(*s.LastActivity) {
			t := e.Timestamp.UTC()
			s.LastActivity = &t
		}
	}
	s.TotalCost = json.Number(totalCost.String())
	for tool, a := range byTool {
		s.ByTool[tool] = ToolSummary{json.Number(a.quantity.String()), json.Number(a.cost.String()), a.events}
	}
	return s
}
