package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ai-usage-tracker/api/internal/handler"
	"ai-usage-tracker/api/internal/repository"
)
func env(key,fallback string)string{if value:=os.Getenv(key);value!=""{return value};return fallback}
func main(){
	logger:=slog.New(slog.NewJSONHandler(os.Stdout,nil))
	port:=env("PORT","8080")
	repo:=repository.New(env("DYNAMODB_ENDPOINT","http://localhost:4566"),env("AWS_REGION","us-east-1"),env("DYNAMODB_TABLE","ai_usage_events"))
	ctx,cancel:=context.WithTimeout(context.Background(),90*time.Second)
	defer cancel()
	if err:=repo.Init(ctx);err!=nil{logger.Error("database initialization failed","error",err);os.Exit(1)}
	server:=&http.Server{
		Addr:":"+port,Handler:handler.New(repo,logger).Routes(),
		ReadHeaderTimeout:5*time.Second,ReadTimeout:10*time.Second,WriteTimeout:30*time.Second,IdleTimeout:60*time.Second,
	}
	stop,unregister:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM)
	defer unregister()
	serverErr:=make(chan error,1)
	go func(){
		logger.Info("api listening","port",port)
		serverErr<-server.ListenAndServe()
	}()
	select{
	case err:=<-serverErr:
		if err!=nil&&!errors.Is(err,http.ErrServerClosed){logger.Error("server failed","error",err);os.Exit(1)}
	case <-stop.Done():
		ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second);defer cancel()
		if err:=server.Shutdown(ctx);err!=nil{logger.Error("shutdown","error",err);_ = server.Close()}
		if err:=<-serverErr;err!=nil&&!errors.Is(err,http.ErrServerClosed){logger.Error("server stopped","error",err)}
	}

}
