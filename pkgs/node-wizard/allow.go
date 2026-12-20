package main

import (
	"fmt"
	"net/netip"
	"os"
	"strings"
)

// maxAllowEntries bounds the list the firewall helper turns into rules.
const maxAllowEntries = 64

// parseAllowList reads the stratum allowlist as the owner typed it: IPv4 or IPv6 addresses
// or CIDR networks, separated by new lines, spaces or commas; "#" starts a comment. It
// returns the entries in canonical form without duplicates, or the first entry it could
// not read.
func parseAllowList(text string) (entries []string, bad string) {
	seen := map[string]bool{}
	for _, line := range strings.Split(text, "\n") {
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = line[:i]
		}
		for _, f := range strings.FieldsFunc(line, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' || r == '\r' }) {
			var canon string
			if strings.Contains(f, "/") {
				p, err := netip.ParsePrefix(f)
				if err != nil {
					return nil, f
				}
				canon = p.Masked().String()
			} else {
				ip, err := netip.ParseAddr(f)
				if err != nil || ip.Zone() != "" {
					return nil, f
				}
				canon = ip.String()
			}
			if seen[canon] {
				continue
			}
			seen[canon] = true
			entries = append(entries, canon)
			if len(entries) > maxAllowEntries {
				return nil, fmt.Sprintf("%d+", maxAllowEntries)
			}
		}
	}
	return entries, ""
}

// readAllowList returns the saved list, one entry per line, for the settings form.
func (a *App) readAllowList() string {
	if a.cfg.StratumAllowFile == "" {
		return ""
	}
	b, err := os.ReadFile(a.cfg.StratumAllowFile)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// writeAllowList saves the list for the firewall helper, which a systemd path unit runs as
// root when the file changes. An empty list means the stratum port is open to everyone.
func (a *App) writeAllowList(entries []string) error {
	data := ""
	if len(entries) > 0 {
		data = strings.Join(entries, "\n") + "\n"
	}
	return atomicWrite(a.cfg.StratumAllowFile, []byte(data), 0o644)
}
