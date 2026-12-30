package main

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

type CheckResult struct {
	URL        string        `json:"url"`
	MonitorID  int           `json:"monitor_id"`
	StatusCode int           `json:"status_code"`
	Latency    time.Duration `json:"latency"`
	Error      error         `json:"error"`
	CheckedAt  time.Time     `json:"checked_at"`
}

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

func monitorURL(ctx context.Context, id int, url string, interval int, results chan<- CheckResult) {

	ticker := time.NewTicker(time.Duration(interval) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			statusCode, elapsed, err := checkURL(ctx, url)

			if ctx.Err() != nil {
				fmt.Printf("Monitor closed: %s\n", url)
				return
			}

			result := CheckResult{
				URL:        url,
				MonitorID:  id,
				StatusCode: statusCode,
				Latency:    elapsed,
				Error:      err,
				CheckedAt:  time.Now().UTC(),
			}

			select {
			case results <- result:
			case <-ctx.Done():
				return
			}

		case <-ctx.Done():
			fmt.Printf("Monitor closed: %s\n", url)
			return
		}

	}

}

func processResults(results <-chan CheckResult) {
	for result := range results {
		updateMonitorStatus(result)
		if result.Error != nil {
			fmt.Printf("ID: %d | URL: %s | Error: %v | Latency: %v\n", result.MonitorID,
				result.URL, result.Error, result.Latency)
			continue
		}
		fmt.Printf("ID: %d | URL: %s | Status: %d | Latency: %v\n", result.MonitorID,
			result.URL, result.StatusCode, result.Latency)
	}
}

func updateMonitorStatus(result CheckResult) {
	status := "down"

	if result.Error == nil &&
		result.StatusCode >= 200 &&
		result.StatusCode <= 299 {

		status = "up"
	}

	mu.Lock()
	defer mu.Unlock()

	for i, monitor := range monitors {
		if monitor.ID == result.MonitorID {
			monitors[i].Status = status
			monitors[i].LastCheckedAt = result.CheckedAt
			monitors[i].LastStatusCode = result.StatusCode
			monitors[i].LastLatency = result.Latency

			break
		}
	}
}
