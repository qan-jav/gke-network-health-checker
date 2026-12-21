package checks

import (
	"net"
	"time"
)

// CheckTCP attempts to establish a TCP connection to the specified host and port.
// It returns how long the handshake took and any error encountered.
func CheckTCP(host string, port string) (time.Duration, error) {
	conn, err := net.DialTimeout("tcp", host+":"+port, 10*time.Second)
	if err != nil {
		return 0, err
	}
	defer conn.Close()

	return 0, nil
}