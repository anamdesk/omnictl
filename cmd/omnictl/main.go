package main

import (
	"fmt"
	"os"
	"runtime/debug"
	"strings"

	"github.com/anamdesk/omnictl/internal/config"
	"github.com/anamdesk/omnictl/internal/drivers"
)

// version is set at build time with -ldflags "-X main.version=v0.1.0".
var version = "dev"

type driverInfo struct {
	Target    string
	Model     string
	Status    string
	EnvPrefix string
}

var availableDrivers = []driverInfo{
	{Target: "huawei-eg8041v5", Model: "Huawei EG8041V5", Status: "supported", EnvPrefix: "HUAWEI_"},
	{Target: "tplink", Model: "TP-Link (placeholder)", Status: "not implemented", EnvPrefix: "TPLINK_"},
}

func printDrivers() {
	fmt.Println("Available targets:")
	fmt.Printf("  %-20s %-26s %-16s %s\n", "TARGET", "MODEL", "STATUS", "ENV PREFIX")
	for _, d := range availableDrivers {
		fmt.Printf("  %-20s %-26s %-16s %s\n", d.Target, d.Model, d.Status, d.EnvPrefix)
	}
	fmt.Println()
	fmt.Println("The old \"huawei\" name still works as an alias, but prefer the explicit target.")
}

func printDeviceTable(devs []drivers.Device) {
	pad := func(s string, n int) string {
		if len(s) > n {
			return s[:n]
		}
		return s + strings.Repeat(" ", n-len(s))
	}
	fmt.Println(pad("HOSTNAME", 24) + pad("IP", 16) + pad("MAC", 20) + pad("PORT", 9) + pad("STATUS", 9) + "ALIAS")
	for _, d := range devs {
		fmt.Println(pad(d.HostName, 24) + pad(d.IP, 16) + pad(d.MAC, 20) + pad(d.Port, 9) + pad(d.Status, 9) + d.Alias)
	}
}

func printVersion() {
	v := version
	if v == "dev" {
		if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
			v = info.Main.Version
		}
	}
	fmt.Printf("omnictl %s\n", v)
}

func printHelp() {
	fmt.Print(`Usage:
  omnictl help
  omnictl drivers
  omnictl version
  omnictl connect <target> <command> [args...]

Targets:
`)
	for _, d := range availableDrivers {
		fmt.Printf("  %-20s %-26s %s\n", d.Target, d.Model, d.Status)
	}
	fmt.Print(`
Commands:
  version      Show omnictl version
  status       Show router status and device table
  devices      List connected devices (--online to show online only)
  block        Block a device by MAC, IP, hostname, or alias (--yes skips prompt)
  unblock      Unblock a device by MAC, IP, hostname, or alias
  unblock-all  Clear all LAN and WLAN blocking rules
  restart      Reboot the router

Examples:
  omnictl drivers
  omnictl version
  omnictl connect huawei-eg8041v5 status
  omnictl connect huawei-eg8041v5 devices
  omnictl connect huawei-eg8041v5 devices --online
  omnictl connect huawei-eg8041v5 block 192.168.18.65 --yes
  omnictl connect huawei-eg8041v5 unblock 192.168.18.65
  omnictl connect huawei-eg8041v5 unblock-all
  omnictl connect huawei-eg8041v5 restart --yes
`)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		printHelp()
		os.Exit(1)
	}

	switch args[0] {
	case "help", "--help", "-h":
		printHelp()
		return
	case "drivers":
		printDrivers()
		return
	case "version", "--version", "-v":
		printVersion()
		return
	}

	if args[0] != "connect" || len(args) < 3 {
		printHelp()
		os.Exit(1)
	}

	target := strings.ToLower(args[1])
	cmd := strings.ToLower(args[2])
	extraArgs := args[3:]

	// Keep the old generic name working, but make the selected model obvious.
	envTarget := target
	if target == "huawei" {
		fmt.Fprintln(os.Stderr, `Note: "huawei" is an alias. Use "huawei-eg8041v5" so the model is explicit.`)
		target = "huawei-eg8041v5"
	}
	if target == "huawei-eg8041v5" {
		envTarget = "huawei"
	}

	switch target {
	case "huawei-eg8041v5":
	case "tplink":
		fmt.Fprintln(os.Stderr, `Target "tplink" is a placeholder and is not implemented yet.`)
		os.Exit(1)
	default:
		fmt.Fprintf(os.Stderr, "Unknown target: %s\nRun \"omnictl drivers\" to see available targets.\n", target)
		os.Exit(1)
	}

	envPath := os.Getenv("OMNICTL_ENV")
	if envPath == "" {
		envPath = ".env.local"
	}
	cfg, err := config.LoadEnv(envTarget, envPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Config error: %v\n", err)
		os.Exit(1)
	}

	var router drivers.RouterInterface
	switch target {
	case "huawei-eg8041v5":
		router, err = drivers.NewHuaweiDriver(cfg)
	default:
		fmt.Fprintf(os.Stderr, "Unknown target: %s\nRun \"omnictl drivers\" to see available targets.\n", target)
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
	case "devices":
		onlineOnly, err := parseDevicesArgs(extraArgs)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		devs, err := router.ListDevices(onlineOnly)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		printDeviceTable(devs)
	case "block":
		target, force, err := parseBlockArgs(extraArgs)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		if err := router.BlockDevice(target, force); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "unblock":
		target, err := parseTargetArg("unblock", extraArgs)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		if err := router.UnblockDevice(target); err != nil {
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
		fmt.Fprintf(os.Stderr, "Unknown command: %s\nRun \"omnictl help\" to see available commands.\n", cmd)
		os.Exit(1)
	}
}
