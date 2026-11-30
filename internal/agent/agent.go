// Package agent pushes stats to the server on an interval.
package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/khaledbazizi/gowatch/internal/collect"
)

// Run sends a report now, then every interval, until ctx is cancelled.
func Run(ctx context.Context, serverURL, token string, interval time.Duration) error {
	client := &http.Client{Timeout: 5 * time.Second}
	url := strings.TrimRight(serverURL, "/") + "/api/report"

	send := func() {
		if err := push(ctx, client, url, token); err != nil {
			log.Println("push failed:", err)
		}
	}

	send()
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
			send()
		}
	}
}

func push(ctx context.Context, c *http.Client, url, token string) error {
	s, err := collect.Snapshot()
	if err != nil {
		return err
	}
	body, err := json.Marshal(s)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("server answered %s", resp.Status)
	}
	return nil
}
