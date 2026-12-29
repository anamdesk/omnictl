package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/anamdesk/omnictl/internal/config"
	"github.com/anamdesk/omnictl/internal/drivers"
)

func printHelp() {
	fmt.Print(`Usage: omnictl connect <vendor> <command> [args...]

Vendors:
  huawei       Huawei EG8041V5 router
  tplink       TP-Link router (placeholder)

Commands:
  status       Show router status and device table
  unblock-all  Clear all LAN and WLAN blocking rules
  restart      Reboot the router
`)
}

func main() {
	args := os.Args[1:]
	if len(args) < 3 || args[0] != "connect" {
		printHelp()
		os.Exit(1)
	}

	vendor := strings.ToLower(args[1])
	cmd := strings.ToLower(args[2])
	extraArgs := args[3:]

	// Load config from .env.local or interactive prompt
	envPath := os.Getenv("OMNICTL_ENV")
	if envPath == "" {
		envPath = ".env.local"
	}
	cfg, err := config.LoadEnv(vendor, envPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Config error: %v\n", err)
		os.Exit(1)
	}

	var router drivers.RouterInterface

	switch vendor {
	case "huawei":
		router, err = drivers.NewHuaweiDriver(cfg)
	case "tplink":
		router, err = drivers.NewTPLinkDriver(cfg)
	default:
		fmt.Fprintf(os.Stderr, "Unknown vendor: %s\n", vendor)
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Driver init error: %v\n", err)
		os.Exit(1)
	}

	// Login first
	if err := router.Login(); err != nil {
		fmt.Fprintf(os.Stderr, "Login failed: %v\n", err)
		os.Exit(1)
	}

	// Dispatch command
	switch cmd {
	case "status":
		if err := router.GetStatus(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "unblock-all":
		if err := router.UnblockAll(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "restart":
		yes := false
		for _, arg := range extraArgs {
			if arg == "--yes" {
				yes = true
			}
		}
		if err := router.Restart(yes); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", cmd)
		os.Exit(1)
	}
}
