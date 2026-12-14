package main

import (
	"net/url"
	"os"
	"regexp"
	"strings"
)

const defaultTycoonURL = "https://tycoon.sodaxscan.com"

var tycoonMessageID = regexp.MustCompile(`^[1-9][0-9]*$`)

func tycoonBaseFromEnv() string {
	raw, ok := os.LookupEnv("TYCOON_URL")
	if !ok {
		return defaultTycoonURL
	}
	return resolveTycoonBase(raw)
}

func resolveTycoonBase(raw string) string {
	base := strings.TrimRight(strings.TrimSpace(raw), "/")
	u, err := url.Parse(base)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.RawQuery != "" || u.Fragment != "" {
		return ""
	}
	return base
}

func tycoonHome(base string) string {
	if base == "" {
		return ""
	}
	return base + "/"
}

func tycoonReplay(base, id string) string {
	if base == "" || !tycoonMessageID.MatchString(id) {
		return ""
	}
	return base + "/replay/msg-" + id
}
