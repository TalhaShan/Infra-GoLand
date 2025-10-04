package main

import (
	"context"
	"fmt"
	"infraWork/internal/config"
	"infraWork/internal/handlers/students"
	"infraWork/internal/storage/sqlite"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	//load config
	cfg := config.MustLoad()
	//database setup
	storage, err := sqlite.New(cfg)
	if err != nil {
		log.Fatal(err)
	}
	slog.Info("Storeage Initalized")

	//server route
	router := http.NewServeMux()
	router.HandleFunc("POST /api/students", students.New(storage))
	router.HandleFunc("GET /api/students/{id}", students.GetById(storage))
	//setup server
	server := http.Server{
		Addr:    cfg.Addr,
		Handler: router,
	}
	fmt.Println("Server Started Successfully")

	//Lets go for graceful shutdown so lets use another go routine but to make propr use main go rountine shoudl not shutdown
	//out other go routine so let make use of channel to get signals

	done := make(chan os.Signal, 1)                                    //buffer size 1
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM) //when these signal get triggeted we will get unblocke dagain
	go func() {                                                        // go rounite
		err := server.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()
	//we wait here for signal at done and we will blocked until we get the signal
	<-done //blocked main go routine waits until termination signal received

	slog.Info("Starting Shutting down the server") //structure logging slog

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel() //ensures that even if your server shuts down early, crashes, or exits normally, the context and its timeout logic are cleaned up properly.
	//short way
	if err := server.Shutdown(ctx); err != nil {
		slog.Error("Failded to shutdown the server", slog.String("error", err.Error()))
	}
	//long way
	/*
		err := server.Shutdown(ctx)
		if err != nil {
			slog.Error("Failded to shutdown the server", slog.String("error", err.Error()))
		}
	*/

	slog.Info("Server shutdown Successfully")
}
