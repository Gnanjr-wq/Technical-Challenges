// Package handler translates HTTP requests into domain and repository operations.
package handler

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"ai-usage-tracker/api/internal/domain"
)

type Repository interface {
	Put(context.Context,domain.Event)error
	Query(context.Context,string,string,int)([]domain.Event,error)
	Health(context.Context)error
}

type Handler struct {
	repo Repository
	log *slog.Logger
	now func()time.Time
}
func New(repo Repository, logger *slog.Logger)*Handler{
	return &Handler{repo:repo,log:logger,now:time.Now}
}
func (h *Handler) Routes()http.Handler{
	mux:=http.NewServeMux()
        mux.HandleFunc("GET /developers", h.developers)
	mux.HandleFunc("POST /events",h.create)
	mux.HandleFunc("GET /developers/{id}/events",h.events)
	mux.HandleFunc("GET /developers/{id}/summary",h.summary)
	mux.HandleFunc("GET /health",h.health)
	return h.logging(mux)
}

func write(w http.ResponseWriter,status int,v any){
	w.Header().Set("Content-Type","application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func bad(w http.ResponseWriter,field,msg string){
	write(w,http.StatusBadRequest,map[string]any{"errors":[]domain.FieldError{{Field:field,Message:msg}}})
}
func (h *Handler) fail(w http.ResponseWriter,r *http.Request,err error){
	h.log.Error("repository error","method",r.Method,"path",r.URL.Path,"error",err)
	write(w,http.StatusServiceUnavailable,map[string]string{"error":"armazenamento temporariamente indisponível"})
}
func missing(w http.ResponseWriter){write(w,http.StatusNotFound,map[string]string{"error":"developer sem dados"})}

func (h *Handler) create(w http.ResponseWriter,r *http.Request){
	r.Body=http.MaxBytesReader(w,r.Body,64*1024)
	d:=json.NewDecoder(r.Body)
	var raw map[string]json.RawMessage
	if err:=d.Decode(&raw);err!=nil||raw==nil{
		bad(w,"body","JSON inválido; envie um objeto");return
	}
	var extra any
	if err:=d.Decode(&extra);err!=io.EOF{bad(w,"body","envie apenas um objeto JSON");return}
	event,errs:=domain.Validate(raw,h.now())
	if len(errs)>0{write(w,http.StatusBadRequest,map[string]any{"errors":errs});return}
	if err:=h.repo.Put(r.Context(),event);err!=nil{h.fail(w,r,err);return}
	write(w,http.StatusCreated,map[string]string{"event_id":event.ID})
}

func (h *Handler) events(w http.ResponseWriter,r *http.Request){
	id:=strings.TrimSpace(r.PathValue("id"))
	if id==""||len(id)>2048{bad(w,"developer_id","inválido");return}
	limit:=20
	if values,exists:=r.URL.Query()["limit"];exists{
		if len(values)!=1{bad(w,"limit","deve ser informado uma vez");return}
		n,err:=strconv.Atoi(values[0]);if err!=nil||n<1||n>100{bad(w,"limit","deve ser um inteiro entre 1 e 100");return};limit=n
	}
	events,err:=h.repo.Query(r.Context(),id,"",limit)
	if err!=nil{h.fail(w,r,err);return}
	if len(events)==0{missing(w);return}
	items:=make([]domain.EventView,0,len(events))
	for _,e:=range events{items=append(items,e.View())}
	write(w,http.StatusOK,map[string]any{"items":items})
}

func (h *Handler) summary(w http.ResponseWriter,r *http.Request){
	id:=strings.TrimSpace(r.PathValue("id"))
	if id==""||len(id)>2048{bad(w,"developer_id","inválido");return}
	monthValue:=""
	if values,exists:=r.URL.Query()["month"];exists{
		if len(values)!=1||values[0]==""{bad(w,"month","use YYYY-MM");return}
		monthValue=values[0]
	}
	month,ok:=domain.Month(monthValue,h.now())
	if !ok{bad(w,"month","use YYYY-MM");return}
	events,err:=h.repo.Query(r.Context(),id,month,0)
	if err!=nil{h.fail(w,r,err);return}
	if len(events)==0{
		anyEvents,err:=h.repo.Query(r.Context(),id,"",1)
		if err!=nil{h.fail(w,r,err);return}
		if len(anyEvents)==0{missing(w);return}
	}
        if r.URL.Query().Get("include") == "events" {
                h.summaryWithEvents(w, id, month, events)
                return
        }
	write(w,http.StatusOK,domain.CalculateSummary(id,month,events))
}

func (h *Handler) health(w http.ResponseWriter,r *http.Request){
	ctx,cancel:=context.WithTimeout(r.Context(),3*time.Second);defer cancel()
	if err:=h.repo.Health(ctx);err!=nil{h.fail(w,r,err);return}
	write(w,http.StatusOK,map[string]string{"status":"ok"})
}

type statusWriter struct {http.ResponseWriter;status int}
func (w *statusWriter) WriteHeader(s int){w.status=s;w.ResponseWriter.WriteHeader(s)}
func (h *Handler) logging(next http.Handler)http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		start:=time.Now()
		sw:=&statusWriter{ResponseWriter:w,status:200}
		next.ServeHTTP(sw,r)
		h.log.Info("http request","method",r.Method,"path",r.URL.Path,"status",sw.status,"duration_ms",time.Since(start).Milliseconds())
	})
}
