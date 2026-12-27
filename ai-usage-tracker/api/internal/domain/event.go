// Package domain contains business rules independent of HTTP and storage.
package domain

import (
	"encoding/json"
	"regexp"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

var (
	uuidPattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	monthPattern = regexp.MustCompile(`^[0-9]{4}-(0[1-9]|1[0-2])$`)
)

const SortTimeLayout = "2006-01-02T15:04:05.000000000Z"

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type Event struct {
	ID          string
	DeveloperID string
	Tool        string
	Quantity    decimal.Decimal
	Cost        decimal.Decimal
	Timestamp   time.Time
}

type EventView struct {
	ID        string      `json:"event_id"`
	Tool      string      `json:"tool"`
	Quantity  json.Number `json:"quantity"`
	Cost      json.Number `json:"cost_usd"`
	Timestamp time.Time   `json:"timestamp"`
}

func (e Event) View() EventView {
	return EventView{e.ID, e.Tool, json.Number(e.Quantity.String()), json.Number(e.Cost.String()), e.Timestamp.UTC()}
}

func (e Event) SortKey() string {
	return e.Timestamp.UTC().Format(SortTimeLayout) + "#" + e.ID
}

func textField(raw map[string]json.RawMessage, key string) string {
	var s string
	if err := json.Unmarshal(raw[key], &s); err != nil {
		return ""
	}
	return strings.TrimSpace(s)
}

// decimalField keeps decimal precision rather than converting money to float64.
// DynamoDB Number supports at most 38 significant digits and exponents
// within its documented numeric range. Reject unsupported numbers before writing.
func decimalField(raw map[string]json.RawMessage, key string) (decimal.Decimal, bool) {
	b := raw[key]
	if len(b) == 0 || (b[0] != '-' && (b[0] < '0' || b[0] > '9')) {
		return decimal.Zero, false
	}
	d, err := decimal.NewFromString(string(b))
	if err != nil { return decimal.Zero, false }
	if d.IsZero() { return decimal.Zero, true }
	digits := strings.TrimLeft(d.Coefficient().String(), "-")
	significant := strings.TrimRight(digits, "0")
	adjusted := int64(d.Exponent()) + int64(len(digits)) - 1
	if len(significant) > 38 || adjusted < -130 || adjusted > 125 {
		return decimal.Zero, false
	}
	return d, true
}

// Validate accumulates all invalid fields in one pass.
// now is injected so future-timestamp checks are deterministic in unit tests.
func Validate(raw map[string]json.RawMessage, now time.Time) (Event, []FieldError) {
	e := Event{
		ID: strings.ToLower(textField(raw, "event_id")),
		DeveloperID: textField(raw, "developer_id"),
		Tool: "",
	}
	_ = json.Unmarshal(raw["tool"], &e.Tool)
	errs := make([]FieldError, 0)
	add := func(k, m string) { errs = append(errs, FieldError{k, m}) }
	if !uuidPattern.MatchString(e.ID) { add("event_id", "deve ser um UUID válido") }
	if e.DeveloperID == "" { add("developer_id", "é obrigatório e não pode ser vazio") }
	// DynamoDB partition key is limited to 2048 bytes.
	if len(e.DeveloperID) > 2048 { add("developer_id", "excede 2048 bytes") }
	switch e.Tool { case "devin", "copilot", "bedrock": default: add("tool", "deve ser um de: devin, copilot, bedrock") }
	q, ok := decimalField(raw, "quantity")
	if !ok || !q.IsPositive() { add("quantity", "deve ser um número maior que 0 representável no DynamoDB") }
	e.Quantity = q
	c, ok := decimalField(raw, "cost_usd")
	if !ok || c.IsNegative() { add("cost_usd", "deve ser um número maior ou igual a 0 representável no DynamoDB") }
	e.Cost = c
	t, err := time.Parse(time.RFC3339Nano, textField(raw, "timestamp"))
	if err != nil {
		add("timestamp", "deve ser uma data ISO-8601 com fuso horário")
	} else if t.After(now) {
		add("timestamp", "não pode estar no futuro")
	} else {
		e.Timestamp = t.UTC()
	}
	return e, errs
}

// Month resolves a UTC calendar month, defaulting to the current month.
func Month(value string, now time.Time) (string, bool) {
	if value == "" { return now.UTC().Format("2006-01"), true }
	if !monthPattern.MatchString(value) { return "", false }
	_, err := time.Parse("2006-01", value)
	return value, err == nil
}
