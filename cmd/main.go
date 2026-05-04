package main

import (
	"log"
	"os"
	"os/signal"
	"rate_books/internal/app"
	"syscall"
)

func main() {
	application, err := app.NewApp()
	if err != nil {
		log.Fatal("Failed to initialize application: ", err)
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := application.Run(); err != nil {
			log.Fatal("Failed to run application: ", err)
		}
	}()

	<-quit
	log.Println("Received shutdown signal")

	if err := application.Shutdown(); err != nil {
		log.Fatal("Failed to shutdown application: ", err)
	}

	log.Println("Application stopped")
}
