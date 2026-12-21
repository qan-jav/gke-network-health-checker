package checks

import (
	"net"
	"time"
)

// CheckTCP opens a TCP connection to host:port and returns
// how long the handshake took and any error.
func CheckTCP(host string, port string) (time.Duration, error) {
	// join host and port into one address
	address := net.JoinHostPort(host, port)

	// start the stopwatch, connect, stop the stopwatch
	start := time.Now()
	conn, err := net.DialTimeout("tcp", address, 5*time.Second)
	took := time.Since(start)

	if err != nil {
		return took, err
	}
	defer conn.Close()

	return took, nil
}

// StartTCPCheck measures the time taken to perform a TCP check to the specified host and port.
func StartTCPCheck(host string, port string) (time.Duration, error) {
	start := time.Now()
	_, err := CheckTCP(host, port)
	took := time.Since(start)
	return took, err
}	

// Connect with TCP, give up after 5 seconds
func ConnectTCP (host string, port string) (net.Conn, error) {
	conn, err := net.DialTimeout("tcp", host+":"+port, 5*time.Second)
	return conn, err
}

// Stop the Stopwatch, if it failed to connect, return the time and the error
func StopTCPCheck(host string, port string) (time.Duration, error) {
	return 0, nil
}

// Return the time taken to connect and no error
func ReturnTimeAndNoError (host string, port string) (time.Duration, error) {
	return 0, nil
}
