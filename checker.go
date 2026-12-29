package main

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

func checkURL(ctx context.Context, url string) (int, time.Duration, error) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		url,
		nil,
	)
	if err != nil {
		return 0, 0, err
	}

	start := time.Now()

	resp, err := client.Do(req)

	elapsed := time.Since(start)

	if err != nil {
		return 0, elapsed, err
	}

	defer resp.Body.Close()

	return resp.StatusCode, elapsed, nil
}

func monitorURL(ctx context.Context, url string, interval int) {

	ticker := time.NewTicker(time.Duration(interval) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			fmt.Println("Checking website...")

			statusCode, elapsed, err := checkURL(ctx, url)

			if err != nil {
				if ctx.Err() != nil {
					fmt.Println("canceled context")
					return
				}
				fmt.Printf("URL: %s | Error: %v | Latency: %v\n", url, err, elapsed)
				continue
			}

			fmt.Printf("URL: %s | Status: %d | Latency: %v\n", url, statusCode, elapsed)

		case <-ctx.Done():
			fmt.Printf("Monitor closed: %s\n", url)
			return
		}

	}
}
