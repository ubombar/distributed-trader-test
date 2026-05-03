package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"twitter-design/internal/engine"
	"twitter-design/internal/server"
	"twitter-design/internal/settlement"
	"twitter-design/internal/ticker"
)

func main() {
	go func() {
		engine.Run()
	}()

	go func() {
		settlement.Run()
	}()

	go func() {
		ticker.Run()
	}()

	go func() {
		log.Println("Server listening on :8080")
		server.Run()
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	log.Println("shutting down...")
}
