package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"github.com/ibisko/huhuvps/internal/config"
	"github.com/ibisko/huhuvps/internal/ipv6"
)

func main() {
	path := flag.String("c", "", "config file")
	flag.Parse()

	if *path == "" {
		log.Fatalf("-c is required")
	}

	if _, err := config.Load(*path); err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// 只打印，上报逻辑待实现
	ip, err := ipv6.LocalIPv6(context.Background())
	if err != nil {
		log.Fatalf("failed to get IPv6: %v", err)
	}

	fmt.Println(ip)
}
