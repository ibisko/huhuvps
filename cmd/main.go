package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/ibisko/huhuvps/internal/router"
)

func main() {
	fmt.Println("hi world")

	r := router.Setup()

	srv := &http.Server{
		Addr:              "0.0.0.0:18743",
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}

	fmt.Println("listening on", srv.Addr)
}
