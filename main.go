package main

import (
	"fmt"

	"github.com/QandeLand/gke-network-health-checker/checks"
)

func main() {
	sites := []string{"google.com", "github.com", "seb.se"}

	for _, site := range sites {
		ips, took, err := checks.CheckDNS(site)
		if err != nil {
			fmt.Println(site, "DNS FAILED:", err)
			continue
		}
		fmt.Println(site, "->", ips, "took", took)
	}
}