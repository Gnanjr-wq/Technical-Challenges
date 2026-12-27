package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ai-usage-tracker/api/internal/domain"
)

type fake struct{ events []domain.Event; down bool }
func(f *fake)Put(_ context.Context,e domain.Event)error{f.events=append(f.events,e);return nil}
func(f *fake)Query(_ context.Context,id,month string,limit int)([]domain.Event,error){
	var out []domain.Event
	for _,e:=range f.events{
		if e.DeveloperID==id&&(month==""||e.Timestamp.UTC().Format("2006-01")==month){out=append(out,e)}
		if limit>0&&len(out)>=limit{break}
	}
	return out,nil
}
func(f *fake)Health(context.Context)error{if f.down{return errors.New("down")};return nil}
func TestHTTP(t *testing.T){
	repo:=&fake{}
	h:=New(repo,slog.New(slog.NewTextHandler(io.Discard,nil)))
	h.now=func()time.Time{return time.Date(2026,12,27,12,0,0,0,time.UTC)}
	router:=h.Routes()
	cases:=[]struct{method,path,body string;want int}{
		{"POST","/events",`{"event_id":"bad","tool":"wrong","quantity":0,"cost_usd":-1,"timestamp":"2027-01-01T00:00:00Z"}`,400},
		{"POST","/events",`{"event_id":"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c","developer_id":"dev-123","tool":"devin","quantity":12.5,"cost_usd":28.13,"timestamp":"2026-12-15T10:30:00Z"}`,201},
		{"GET","/developers/dev-123/events?limit=1","",200},
		{"GET","/developers/dev-123/events?limit=101","",400},
		{"GET","/developers/absent/events","",404},
		{"GET","/developers/dev-123/summary?month=abc","",400},
		{"GET","/developers/dev-123/summary?month=2026-12","",200},
		{"GET","/developers/dev-123/summary?month=2026-11","",200},
		{"GET","/developers/absent/summary","",404},
		{"GET","/health","",200},
	}
	for _,tc:= range cases{
		rec:=httptest.NewRecorder()
		router.ServeHTTP(rec,httptest.NewRequest(tc.method,tc.path,strings.NewReader(tc.body)))
		if rec.Code!=tc.want{t.Errorf("%s %s expected %d: got %d %s",tc.method,tc.path,tc.want,rec.Code,rec.Body.String())}
		if tc.method==http.MethodPost&&tc.want==400{
			var response struct{Errors []domain.FieldError `json:"errors"`}
			if err:=json.Unmarshal(rec.Body.Bytes(),&response);err!=nil||len(response.Errors)!=6{t.Errorf("errors: %s",rec.Body.String())}
		}
	}
	repo.down=true
	rec:=httptest.NewRecorder();router.ServeHTTP(rec,httptest.NewRequest("GET","/health",nil))
	if rec.Code!=503{t.Fatalf("health down should be 503, got %d",rec.Code)}
}
