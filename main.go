package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/qan-jav/gke-network-health-checker/checks"
)

var dnsDuration = prometheus.NewGaugeVec(
	prometheus.GaugeOpts{
		Name: "dns_duration_seconds",
		Help: "How long the DNS lookup took.",
	},
	[]string{"target"},
)

var tcpDuration = prometheus.NewGaugeVec(
	prometheus.GaugeOpts{
		Name: "tcp_duration_seconds",
		Help: "How long the TCP took to connect.",
	},
	[]string{"target"},
)

var tlsDuration = prometheus.NewGaugeVec(
	prometheus.GaugeOpts{
		Name: "tls_duration_seconds",
		Help: "How long the TLS handshake took.",
	},
	[]string{"target"},
)

var tlsCertDaysLeft = prometheus.NewGaugeVec(
	prometheus.GaugeOpts{
		Name: "tls_cert_days_left",
		Help: "Days until the TLS certificate expires.",
	},
	[]string{"target"},
)

var httpDuration = prometheus.NewGaugeVec(
	prometheus.GaugeOpts{
		Name: "http_duration_seconds",
		Help: "How long the HTTP request took.",
	},
	[]string{"target"},
)

var httpStatus = prometheus.NewGaugeVec(
	prometheus.GaugeOpts{
		Name: "http_status_code",
		Help: "HTTP status code of the response.",
	},
	[]string{"target"},
)

func main() {
	sites := []string{"google.com", "github.com", "seb.se"}

	prometheus.MustRegister(dnsDuration)
	prometheus.MustRegister(tcpDuration)
	prometheus.MustRegister(tlsDuration)
	prometheus.MustRegister(tlsCertDaysLeft)
	prometheus.MustRegister(httpDuration)
	prometheus.MustRegister(httpStatus)

	// run checks in the background
	go runChecks(sites)

	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	http.Handle("/metrics", promhttp.Handler())

	fmt.Println("Starting health check server on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Failed to start server:", err)
	}
}

func runChecks(sites []string) {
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
			dnsDuration.WithLabelValues(site).Set(took.Seconds())

			// 2. TCP check
			tcpTook, err := checks.CheckTCP(site, "443")
			if err != nil {
				fmt.Println(site, "TCP FAILED:", err)
				continue
			}
			fmt.Println(site, "TCP ->", tcpTook)
			tcpDuration.WithLabelValues(site).Set(tcpTook.Seconds())

			// 3. TLS check
			daysLeft, tlsTook, err := checks.CheckTLS(site, "443")
			if err != nil {
				fmt.Println(site, "TLS FAILED:", err)
				continue
			}
			fmt.Println(site, "TLS -> cert valid,", daysLeft, "days left, took", tlsTook)
			tlsDuration.WithLabelValues(site).Set(tlsTook.Seconds())
			tlsCertDaysLeft.WithLabelValues(site).Set(float64(daysLeft))

			// 4. HTTP check
			status, httpTook, err := checks.CheckHTTP("https://" + site)
			if err != nil {
				fmt.Println(site, "HTTP FAILED:", err)
				continue
			}
			fmt.Println(site, "HTTP ->", status, "took", httpTook)
			httpDuration.WithLabelValues(site).Set(httpTook.Seconds())
			httpStatus.WithLabelValues(site).Set(float64(status))
		}

		// wait 30 seconds before the next round
		time.Sleep(30 * time.Second)
	}
}
