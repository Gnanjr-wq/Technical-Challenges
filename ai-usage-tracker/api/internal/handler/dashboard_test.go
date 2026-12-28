package handler

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http/httptest"
	"testing"
	"time"

	"ai-usage-tracker/api/internal/domain"
)

type dashboardStub struct{ Repository }

func (dashboardStub) DeveloperIDs(context.Context) ([]string, error) {
	return []string{"dev-123", "dev-456"}, nil
}
func (dashboardStub) Query(_ context.Context, id, month string, limit int) ([]domain.Event, error) {
	if month == "2026-11" {
		return nil, nil
	}
	return []domain.Event{{ID: "abc", DeveloperID: id, Tool: "devin", Timestamp: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)}}, nil
}
func TestDashboardEndpoints(t *testing.T) {
	routes := New(dashboardStub{}, slog.Default()).Routes()
	for _, tc := range []struct {
		path  string
		count int
	}{
		{"/developers", 2},
		{"/developers/dev-456/summary?month=2026-12&include=events", 1},
		{"/developers/dev-456/summary?month=2026-11&include=events", 0},
		{"/developers/dev-456/summary?month=2026-12", -1},
	} {
		w := httptest.NewRecorder()
		routes.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
		var data struct {
			Items []json.RawMessage `json:"items"`
		}
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &data) != nil || (tc.count < 0 && data.Items != nil) || (tc.count >= 0 && (data.Items == nil || len(data.Items) != tc.count)) {
			t.Fatalf("%s: %d %s", tc.path, w.Code, w.Body.String())
		}
	}
}
