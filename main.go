package main

import (
	"fmt"
	"time"

	"github.com/qan-jav/gke-network-health-checker/checks"
)

func main() {
	sites := []string{"google.com", "github.com", "seb.se"}

	for {
		fmt.Println("--- checking at", time.Now().Format("15:04:05"), "---")

		for _, site := range sites {
			// 1. DNS check
			ips, took, err := checks.CheckDNS(site)
			if err != nil {
				fmt.Println(site, "DNS FAILED:", err)
				continue
			}
			fmt.Println(site, "DNS ->", ips, "took", took)

			// 2. TCP check
			tcpTook, err := checks.CheckTCP(site, "443")
			if err != nil {
				fmt.Println(site, "TCP FAILED:", err)
				continue
			}
			fmt.Println(site, "TCP ->", tcpTook)

			// 3. TLS check
			daysLeft, tlsTook, err := checks.CheckTLS(site, "443")
			if err != nil {
				fmt.Println(site, "TLS FAILED:", err)
				continue
			}
			fmt.Println(site, "TLS -> cert valid,", daysLeft, "days left, took", tlsTook)

			// 4. HTTP check
			status, httpTook, err := checks.CheckHTTP("https://" + site)
			if err != nil {
				fmt.Println(site, "HTTP FAILED:", err)
				continue
			}
			fmt.Println(site, "HTTP ->", status, "took", httpTook)
		}

		// wait 30 seconds before the next round
		time.Sleep(30 * time.Second)
	}
}