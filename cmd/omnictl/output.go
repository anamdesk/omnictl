package main

import (
	"fmt"
	"strings"

	"github.com/anamdesk/omnictl/internal/drivers"
)

func padRight(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s + strings.Repeat(" ", n-len(s))
}

func printDeviceTable(devs []drivers.Device) {
	fmt.Println(padRight("HOSTNAME", 24) + padRight("IP", 16) + padRight("MAC", 20) + padRight("PORT", 9) + padRight("STATUS", 9) + "ALIAS")
	for _, d := range devs {
		fmt.Println(padRight(d.HostName, 24) + padRight(d.IP, 16) + padRight(d.MAC, 20) + padRight(d.Port, 9) + padRight(d.Status, 9) + d.Alias)
	}
}

func printBlocked(entries []drivers.BlockedEntry) {
	if len(entries) == 0 {
		fmt.Println("No blocked entries.")
		return
	}
	fmt.Println(padRight("TYPE", 6) + padRight("SSID", 10) + padRight("MAC", 20) + "NAME")
	for _, e := range entries {
		ssid := e.SSID
		if ssid == "" {
			ssid = "-"
		}
		fmt.Println(padRight(e.Network, 6) + padRight(ssid, 10) + padRight(e.MAC, 20) + e.Name)
	}
}
