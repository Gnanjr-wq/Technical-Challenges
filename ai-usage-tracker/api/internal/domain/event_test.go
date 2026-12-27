package domain

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

func raw(t *testing.T, payload string) map[string]json.RawMessage {
	t.Helper()
	var m map[string]json.RawMessage
	if err := json.Unmarshal([]byte(payload), &m); err != nil { t.Fatal(err) }
	return m
}

func TestValidateCollectsAllErrors(t *testing.T) {
	now := time.Date(2026,12,27,12,0,0,0,time.UTC)
	_, errs := Validate(raw(t, `{"event_id":"bad","developer_id":" ","tool":"other","quantity":0,"cost_usd":-2,"timestamp":"2027-01-01T00:00:00Z"}`), now)
	if len(errs) != 6 { t.Fatalf("expected 6 validation errors, got %v", errs) }
}

func TestValidateValidAndUTC(t *testing.T) {
	now := time.Date(2026,12,27,12,0,0,0,time.UTC)
	e, errs := Validate(raw(t, `{"event_id":"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c","developer_id":" dev-123 ","tool":"devin","quantity":12.5,"cost_usd":0,"timestamp":"2026-12-15T10:30:00-03:00"}`), now)
	if len(errs) != 0 { t.Fatal(errs) }
	if e.DeveloperID != "dev-123" || e.Timestamp.Format(time.RFC3339) != "2026-12-15T13:30:00Z" || !e.Cost.IsZero() { t.Fatalf("unexpected event: %+v", e) }
}

func TestMissingNumericFieldAndWrongTypes(t *testing.T) {
	now := time.Date(2026,12,27,12,0,0,0,time.UTC)
	_, errs := Validate(raw(t, `{"event_id":"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c","developer_id":"dev-123","tool":"devin","quantity":"1","timestamp":"2026-12-15T10:30:00Z"}`), now)
	if len(errs)!=2 || errs[0].Field!="quantity" || errs[1].Field!="cost_usd" { t.Fatal(errs) }
}

func TestSortKeySeparatesEqualTimestampAndSortsFraction(t *testing.T) {
	tm := time.Date(2026,12,15,10,30,0,0,time.UTC)
	a:=Event{ID:"a",Timestamp:tm}
	b:=Event{ID:"b",Timestamp:tm}
	c:=Event{ID:"a",Timestamp:tm.Add(time.Nanosecond)}
	if !(a.SortKey()<b.SortKey() && b.SortKey()<c.SortKey()) { t.Fatal(a.SortKey(),b.SortKey(),c.SortKey()) }
}

func TestMonth(t *testing.T) {
	now:=time.Date(2026,12,27,12,0,0,0,time.UTC)
	for _, tc:=range []struct{ in,want string; ok bool }{
		{"","2026-12",true},{"2026-11","2026-11",true},{"abc","",false},{"2026-13","",false},{"2026-1","",false},
	}{
		got,ok:=Month(tc.in,now)
		if got!=tc.want || ok!=tc.ok { t.Errorf("Month(%q) = %q,%v",tc.in,got,ok) }
	}
}

func TestCalculateSummaryAccurateDecimalsAndTools(t *testing.T) {
	t1:=time.Date(2026,12,15,9,0,0,0,time.UTC); t2:=t1.Add(time.Hour)
	n:=func(s string)decimal.Decimal{return decimal.RequireFromString(s)}
	s:=CalculateSummary("dev-123","2026-12",[]Event{
		{Tool:"devin",Quantity:n("12.5"),Cost:n("0.1"),Timestamp:t2},
		{Tool:"copilot",Quantity:n("40"),Cost:n("0.2"),Timestamp:t1},
		{Tool:"devin",Quantity:n("1.75"),Cost:n("0.003"),Timestamp:t1},
	})
	if s.TotalCost!="0.303" || s.TotalEvents!=3 || s.ByTool["devin"].Quantity!="14.25" || s.ByTool["devin"].Events!=2 || s.ByTool["bedrock"].Cost!="0" || !s.LastActivity.Equal(t2) {
		t.Fatalf("unexpected summary: %+v",s)
	}
}

func TestEmptySummary(t *testing.T){
	s:=CalculateSummary("dev-123","2026-12",nil)
	if s.TotalEvents!=0 || s.TotalCost!="0" || s.LastActivity!=nil || len(s.ByTool)!=3 {t.Fatal(s)}
}
