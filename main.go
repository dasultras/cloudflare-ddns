package main

import (
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"regexp"
	"strings"
	"time"
)

func sources(mode, router string) (string, []string, error) {
	providers := []string{"https://api4.ipify.org", "https://ipinfo.io/ip"}
	if mode == "" {
		mode = "external"
		if router != "" {
			mode = "upnp"
		}
	}
	switch mode {
	case "external":
		return "", providers, nil
	case "upnp", "upnp-fallback":
		if router == "" {
			return "", nil, errors.New("IGD_URL required for UPnP")
		}
		if mode == "upnp" {
			providers = nil
		}
		return router, providers, nil
	default:
		return "", nil, errors.New("set IP_SOURCE to upnp, external or upnp-fallback")
	}
}

func detect(router string, providers []string) (string, error) {
	if router != "" {
		ip, err := routerIP(router)
		if err == nil {
			return ip, nil
		}
		if len(providers) == 0 {
			return "", err
		}
		slog.Warn("router failed, using external IPv4", "error", err)
	}
	for _, endpoint := range providers {
		data, err := request("GET", endpoint, "", "", "")
		if ip := strings.TrimSpace(string(data)); err == nil && valid(ip) {
			return ip, nil
		}
		slog.Warn("external IPv4 unavailable", "provider", endpoint)
	}
	return "", errors.New("no public IPv4 available")
}

func run() error {
	check := flag.Bool("check-ip", false, "print detected IPv4 without contacting Cloudflare DNS")
	health := flag.Bool("health", false, "check last successful sync")
	flag.Parse()
	interval := time.Minute
	if value := os.Getenv("INTERVAL"); value != "" {
		d, err := time.ParseDuration(value)
		if err != nil || d < 30*time.Second || d > 24*time.Hour {
			return errors.New("INTERVAL must be between 30s and 24h")
		}
		interval = d
	}
	const marker = "/tmp/last-sync"
	if *health {
		info, err := os.Stat(marker)
		if err != nil || time.Since(info.ModTime()) > 3*interval {
			return errors.New("no recent successful sync")
		}
		return nil
	}
	router, providers, err := sources(os.Getenv("IP_SOURCE"), os.Getenv("IGD_URL"))
	if err != nil {
		return err
	}
	if *check {
		ip, err := detect(router, providers)
		if err != nil {
			return err
		}
		fmt.Println(ip)
		return nil
	}
	zone := os.Getenv("CLOUDFLARE_ZONE_ID")
	token := os.Getenv("CLOUDFLARE_API_TOKEN")
	if !regexp.MustCompile("^[a-fA-F0-9]{32}$").MatchString(zone) || token == "" {
		return errors.New("set CLOUDFLARE_ZONE_ID and CLOUDFLARE_API_TOKEN")
	}
	names := strings.Split(os.Getenv("DOMAINS"), ",")
	domain := regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,63}$`)
	for i, v := range names {
		names[i] = strings.ToLower(strings.TrimSpace(v))
		if len(names[i]) > 253 || !domain.MatchString(names[i]) {
			return errors.New("invalid DOMAINS")
		}
	}
	base := "https://api.cloudflare.com/client/v4/zones/" + zone + "/dns_records"
	for {
		ip, err := detect(router, providers)
		if err != nil {
			slog.Error("skipping DNS sync", "error", err)
		} else {
			ok := true
			for _, name := range names {
				if err := syncRecord(base, token, name, ip); err != nil {
					ok = false
					slog.Error("sync failed", "name", name, "error", err)
				}
			}
			if ok {
				if err := os.WriteFile(marker, []byte(ip), 0600); err != nil {
					return err
				}
			}
		}
		time.Sleep(interval)
	}
}

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	if err := run(); err != nil {
		slog.Error("cloudflare-ddns", "error", err)
		os.Exit(1)
	}
}
