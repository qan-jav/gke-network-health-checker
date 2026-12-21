package checks

import (
	"net/http"
	"time"
)

// CheckHTTP sends a GET request and returns the status code
// and how long the response took.
func CheckHTTP(url string) (int, time.Duration, error) {
	client := http.Client{Timeout: 10 * time.Second}

	start := time.Now()
	resp, err := client.Get(url)
	took := time.Since(start)

	if err != nil {
		return 0, took, err
	}
	defer resp.Body.Close()

	return resp.StatusCode, took, nil
}