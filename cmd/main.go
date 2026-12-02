package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/ibisko/huhuvps/internal/router"
)

func main() {
	r := router.Setup()
	/* for _, router := range r.Routes() {
		fmt.Println("Path:", router.Path)
		fmt.Println("Method:", router.Method)
	} */

	srv := &http.Server{
		// Addr:              "0.0.0.0:18743",
		Addr:              "127.0.0.1:18743",
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}

	fmt.Println("listening on", srv.Addr)
}
