package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/ibisko/huhuvps/internal/config"
	"github.com/ibisko/huhuvps/internal/router"
)

func main() {
	path := flag.String("c", "", "config file")
	flag.Parse()

	if *path == "" {
		log.Fatalf("-c is required")
	}

	cfg, err := config.Load(*path)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	r := router.Setup(cfg.Auth)
	/* for _, router := range r.Routes() {
		fmt.Println("Path:", router.Path)
		fmt.Println("Method:", router.Method)
	} */

	srv := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}

	fmt.Println("listening on", srv.Addr)
}
