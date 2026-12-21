package checks

import (
	"net"
	"time"
)

// CheckTCP attempts to establish a TCP connection to the specified host and port.
// It returns how long the handshake took and any error encountered.
func CheckTCP(host string, port string) (time.Duration, error) {
	// Make "address" with net.JoinHostPort(host, port)
	// Start the stopwatch (start := ...)
	address := net.JoinHostPort(host, port)
	start := time.Now()
	conn, err := net.DialTimeout("tcp", address, 10*time.Second)  // ✏️ EDIT C: use address, and 5 seconds
	// Stop the stopwatch (took := ...)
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

// Close the connection, if it was established
func CloseTCPConnection(connection net.Conn) error {
	if connection != nil {
		return connection.Close()
	}
}

// Return the time taken to connect and no error
func ReturnTimeAndNoError (host string, port string) (time.Duration, error) {
	return 0, nil
}
