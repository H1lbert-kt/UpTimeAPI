package main

import (
	"fmt"
	"net/http"
	"time"
)

func checkURL(url string) (int, time.Duration, error) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	start := time.Now()

	resp, err := client.Get(url)

	elapsed := time.Since(start)

	if err != nil {
		return 0, elapsed, err
	}
	defer resp.Body.Close()

	return resp.StatusCode, elapsed, nil
}

func monitorURL(url string, interval int) {

	ticker := time.NewTicker(time.Duration(interval) * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		statusCode, elapsed, err := checkURL(url)

		if err != nil {
			fmt.Printf("URL: %s | Error: %v | Latency: %v\n", url, err, elapsed)
			continue
		}

		fmt.Printf("URL: %s | Status: %d | Latency: %v\n", url, statusCode, elapsed)
	}

}
