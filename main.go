package main

import (
	"fmt"

	"github.com/qan-jav/gke-network-health-checker/checks"
)

func main() {
	sites := []string{"google.com", "github.com", "seb.se"}

	for _, site := range sites {
		// DNS check
		ips, took, err := checks.CheckDNS(site)
		if err != nil {
			fmt.Println(site, "DNS FAILED:", err)
			continue
		}
		fmt.Println(site, "DNS ->", ips, "took", took)

		// HTTP check
		status, took, err := checks.CheckHTTP("https://" + site)
		if err != nil {
			fmt.Println(site, "HTTP FAILED:", err)
			continue
		}

		// TCP check
		tcpTook, err := checks.StartTCPCheck(site, "443")
		if err != nil {
			fmt.Println(site, "TCP FAILED:", err)
			continue
		}
		fmt.Println(site, "TCP ->", tcpTook)
		fmt.Println(site, "HTTP ->", status, "took", took)
	}
}