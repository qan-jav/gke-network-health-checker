package checks

import (
	"net"
	"time"
)

// CheckDNS looks up a hostname and returns its IP addresses
// and how long the lookup took.
func CheckDNS(host string) ([]string, time.Duration, error) {
	start := time.Now()
	ips, err := net.LookupHost(host)
	took := time.Since(start)
	return ips, took, err
}