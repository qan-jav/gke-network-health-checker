package checks

import (
	"net"
	"time"
	"crypto/tls"
)

func CheckTLS (host string, port string) (time.Duration, error) {
	fmt.PrintIn("Checking TLS for host:", host, "port:", port)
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
	fmt.PrintIn("The TLS certificate is valid from", cert.NotBefore)
	daysLeft := int(time.Until(cert.NotAfter).Hours() / 24)
	fmt.PrintIn("The TLS certificate expires on", cert.NotAfter)

	return daysLeft, took, nil
}