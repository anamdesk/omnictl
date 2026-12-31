package main

import (
	"fmt"
	"strings"
)

func parseDevicesArgs(args []string) (bool, error) {
	onlineOnly := false
	for _, arg := range args {
		switch arg {
		case "--online":
			onlineOnly = true
		default:
			return false, fmt.Errorf("unknown flag for devices: %s", arg)
		}
	}
	return onlineOnly, nil
}

func parseBlockArgs(args []string) (string, bool, error) {
	target := ""
	force := false
	for _, arg := range args {
		switch {
		case arg == "--yes":
			force = true
		case strings.HasPrefix(arg, "-"):
			return "", false, fmt.Errorf("unknown flag for block: %s", arg)
		case target == "":
			target = arg
		default:
			return "", false, fmt.Errorf("block expects one target")
		}
	}
	if target == "" {
		return "", false, fmt.Errorf("block requires a device target (MAC, IP, hostname, or alias)")
	}
	return target, force, nil
}

func parseTargetArg(cmd string, args []string) (string, error) {
	if len(args) != 1 || strings.HasPrefix(args[0], "-") {
		return "", fmt.Errorf("%s requires one device target (MAC, IP, hostname, or alias)", cmd)
	}
	return args[0], nil
}
