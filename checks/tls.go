package checks

import (
	"net"
	"time"
	"crypto/tls"
)

func CheckTLS (host string, port string) (int, time.Duration, error) {
    address := net.JoinHostPort(host, port)

	// Start the stopwatch, connect, stop the stopwatch
	start := time.Now()
	conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 5 * time.Second}, "tcp", address, nil)
	took := time.Since(start)	
	if err != nil {
		return 0, took, err
	}
	defer conn.Close()	

	// Get the server's certificate and work out days until it expires
	cert := conn.ConnectionState().PeerCertificates[0]
	daysLeft := int(time.Until(cert.NotAfter).Hours() / 24)

	return daysLeft, took, nil
}