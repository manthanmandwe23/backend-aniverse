package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"time"
)

type resendEmailPayload struct {
	From    string   `json:"from"`
	To      []string `json:"to"`
	Subject string   `json:"subject"`
	Text    string   `json:"text"`
	Html    string   `json:"html,omitempty"`
}

// SendEmailResend sends an email using Resend API (https://resend.com).
// Environment variables:
//   RESEND_API_KEY  -> required
//   RESEND_FROM     -> optional, fallback to provided default in code
func SendEmailResend(to, subject, message string) error {
	apiKey := os.Getenv("RESEND_API_KEY")
	if apiKey == "" {
		return fmt.Errorf("RESEND_API_KEY not set")
	}

	from := os.Getenv("RESEND_FROM")
	if from == "" {
		// fallback to the email you provided
		from = "manthanmandwe08@gmail.com"
	}

	payload := resendEmailPayload{
		From:    from,
		To:      []string{to},
		Subject: subject,
		Text:    message,
		Html:    "<strong>" + message + "</strong>",
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", "https://api.resend.com/emails", bytes.NewReader(bodyBytes))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, _ := ioutil.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return fmt.Errorf("resend error: %s", string(respBody))
	}
	return nil
}
