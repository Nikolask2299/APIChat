package main

import (
	"apichat/Service/chats/internal/app"
	"apichat/Service/chats/internal/server"
	"apichat/Service/chats/pkg/config"
	"apichat/Service/chats/pkg/sql/postgres"
	"log/slog"
	"net/http"
	"os"

    _ "github.com/swaggo/http-swagger"
)

const (
    envLocal = "LOCAL"
    envDev   = "DEV"
    envProd  = "PROD"
)

// @title           Swagger Example API
// @version         2.0
// @description     This is a sample server.
// @host      localhost:8080
// @BasePath  /chats
func main() {
	loger := setupLogger(config.ReturnLevelLogger())
	loger = loger.With(slog.String("env", "local"))

	loger.Info("initializing server") 
    
    confPost, err := config.ReturnedDatabase()
    if err!= nil {
        loger.Error("error initializing config", slog.String("error", err.Error()))
        panic(err)
    }

	loger.Info("connecting to database " + confPost.DBName)
    postgDB, err := postgres.NewPostgresGorm(confPost.User, confPost.Password, confPost.DBName, confPost.Host, confPost.Port)
    if err != nil {
        loger.Error("error initializing postgres", slog.String("error", err.Error()))
        panic(err)
    }

    nwApp := app.NewChatApp(loger, *postgDB)
    serv := server.NewChatServer(nwApp, *loger)

    http.HandleFunc("/chats/", serv.CreateChat)
    http.HandleFunc("/chats/{id}", serv.ChatGetOrDelete)
    http.HandleFunc("/chats/{id}/messages/", serv.CreateMessage)


    loger.Info("initializing server config")
    confServer, err := config.RetuneServerConfig()
    if err!= nil {
        loger.Error("error initializing config", slog.String("error", err.Error()))
        panic(err)
    }

    loger.Info("Starting server..." + confServer.Host + " " + confServer.Port)
    err = http.ListenAndServe(confServer.Host + ":" + confServer.Port, nil) 
    if err != nil {
        loger.Error("error starting server", slog.String("error",err.Error()))
        panic(err)
    }
}

func setupLogger(env string) *slog.Logger {
	var logger *slog.Logger

    switch env {
    case envLocal:
        logger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
    case envDev:
        logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
    case envProd:
        logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
    default:
        logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
    }

    return logger
}