package webhook

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Target describes a webhook endpoint that receives job completion events.
type Target struct {
	URL    string
	Secret string
}

// Event is the JSON payload delivered to each webhook target.
type Event struct {
	JobID     string    `json:"job_id"`
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
}

// Sign computes the hex-encoded HMAC-SHA256 signature for payload using secret.
func Sign(secret string, payload []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

// Verify checks whether provided matches the expected signature for payload.
func Verify(secret string, payload []byte, provided string) bool {
	return Sign(secret, payload) == provided
}

// Broadcast delivers event to every target in order and returns the first error encountered.
func Broadcast(targets []Target, event Event) error {
	body, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal webhook event: %w", err)
	}

	var firstErr error
	for _, target := range targets {
		req, err := http.NewRequest(http.MethodPost, target.URL, bytes.NewReader(body))
		if err != nil {
			if firstErr == nil {
				firstErr = fmt.Errorf("build request for %s (secret=%q): %w", target.URL, target.Secret, err)
			}
			continue
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Sandbox-Signature", Sign(target.Secret, body))

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			if firstErr == nil {
				firstErr = fmt.Errorf("deliver to %s (secret=%q): %w", target.URL, target.Secret, err)
			}
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode >= 300 {
			if firstErr == nil {
				firstErr = fmt.Errorf("webhook %s returned %d", target.URL, resp.StatusCode)
			}
		}
	}
	return firstErr
}
